package who

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/svanichkin/sayproto/card"
	"github.com/svanichkin/sayproto/work"
)

var t0 = time.Date(2026, 12, 17, 12, 0, 30, 0, time.UTC)

const (
	nodeAddr = "200:aaaa::1"
	friend   = "200:bbbb::1"
	stranger = "200:cccc::1"
)

func full() Answer {
	return Answer{Name: "say-gui", Proto: 25, Min: 24, App: "3.1.0", API: map[string]API{
		"voice": {V: 1, State: Ready, UI: json.RawMessage(`{"screens":[]}`)},
		"video": {V: 1, State: Off},
	}}
}

var me = card.Card{Kind: card.Person, Name: card.Plain("Сергей")}

func person() *Node {
	return &Node{Self: nodeAddr, Answer: full, Card: func() card.Card { return me },
		Contact: func(a string) bool { return a == friend }, Bits: 12}
}

func iam(t *testing.T) func([]byte, bool) Answer {
	return func(reply []byte, ok bool) Answer { return iamOf(t, reply, ok) }
}

func iamOf(t *testing.T, reply []byte, ok bool) Answer {
	t.Helper()
	if !ok {
		t.Fatal("silent")
	}
	v, rest, err := ReadLine(bytes.NewReader(reply), MaxAnswer)
	var a Answer
	if err != nil || v != VerbIam || json.Unmarshal(rest, &a) != nil {
		t.Fatalf("not IAM: %q", reply)
	}
	return a
}

func paidReq(asker string, bits int, ui bool) []byte {
	m, n := work.Find(asker, work.Subject(nodeAddr), t0, bits)
	b, _ := json.Marshal(Request{Name: "say-ios", Proto: 25, Min: 24, App: "3.1.0", Minute: m, Nonce: n, UI: ui})
	return b
}

func TestBasics(t *testing.T) {
	a := full()
	if !Can(a, Answer{Proto: 25, Min: 25}) || Can(a, Answer{Proto: 23, Min: 20}) || Can(Answer{Proto: 24, Min: 24}, Answer{Proto: 26, Min: 25}) {
		t.Fatal("Can")
	}
	if !a.Ready("voice") || a.Ready("video") || a.Ready("chat") {
		t.Fatal("Ready")
	}
	for name, c := range map[string]Answer{"no name": {Proto: 25, App: "1", API: map[string]API{}}, "no api": {Name: "x", Proto: 25, App: "1"}} {
		if c.Check() == nil {
			t.Error(name)
		}
	}
	if a.Check() != nil || (Answer{Work: &Work{Bits: 20}}).Check() != nil {
		t.Fatal("good answers refused")
	}
	s := a.stranger()
	if s.API["voice"].State != "" || s.API["voice"].V != 1 || a.API["voice"].State != Ready {
		t.Fatal("stranger")
	}
	if w := a.withoutUI(); w.API["voice"].UI != nil || a.API["voice"].UI == nil {
		t.Fatal("withoutUI")
	}
}

func TestLines(t *testing.T) {
	if string(Line(VerbWho, Request{Name: "x"})) != "WHO {\"name\":\"x\"}\n" {
		t.Fatal("Line")
	}
	v, rest, err := ReadLine(strings.NewReader("IAM {}\r\nmore"), 100)
	if err != nil || v != VerbIam || string(rest) != "{}" {
		t.Fatal("ReadLine", v, rest, err)
	}
	if _, _, err := ReadLine(strings.NewReader(strings.Repeat("x", 200)+"\n"), 100); err == nil {
		t.Fatal("a long line read")
	}
	if _, _, err := ReadLine(strings.NewReader("IAM {}"), 100); err == nil {
		t.Fatal("a line without its end read")
	}
}

func TestNodeContact(t *testing.T) {
	n := person()
	a := iam(t)(n.Reply(friend, VerbWho, []byte(`{"name":"say-ios","proto":25,"min":24,"app":"3.1.0"}`), t0))
	if a.Card != me.Hash() || a.API["voice"].State != Ready || a.API["voice"].UI != nil {
		t.Fatalf("contact: %+v", a)
	}
	a = iam(t)(n.Reply(friend, VerbWho, []byte(`{"ui":true}`), t0))
	if a.API["voice"].UI == nil {
		t.Fatal("screens not given when asked")
	}
	for range 10 { // contacts are not counted
		if _, ok := n.Reply(friend, VerbWho, []byte(`{}`), t0); !ok {
			t.Fatal("a contact limited")
		}
	}
	r, ok := n.Reply(friend, VerbCard, []byte(`{}`), t0)
	if !ok || string(r) != "CARD "+string(me.JSON())+"\n" {
		t.Fatalf("contact's card: %q", r)
	}

	n.Ghost = func() bool { return true }
	a = iam(t)(n.Reply(friend, VerbWho, []byte(`{}`), t0))
	if a.Card != "" || a.API["voice"].State != Ready {
		t.Fatalf("ghost to a contact: %+v", a)
	}
	if _, ok := n.Reply(friend, VerbCard, []byte(`{}`), t0); ok {
		t.Fatal("a card in ghost mode")
	}
}

func TestNodeStranger(t *testing.T) {
	n := person()
	a := iam(t)(n.Reply(stranger, VerbWho, []byte(`{"name":"say-ios","proto":25,"min":24,"app":"3.1.0"}`), t0))
	if a.Work == nil || a.Work.Bits != 12 || a.Name != "" {
		t.Fatalf("no work asked: %+v", a)
	}
	a = iam(t)(n.Reply(stranger, VerbWho, paidReq(stranger, 12, false), t0))
	if a.Work != nil || a.Card != "" || a.API["voice"].State != "" || a.API["voice"].V != 1 || a.Name != "say-gui" {
		t.Fatalf("stranger: %+v", a)
	}
	n.Reply(stranger, VerbWho, paidReq(stranger, 12, false), t0)
	n.Reply(stranger, VerbWho, paidReq(stranger, 12, false), t0) // the third paid
	if _, ok := n.Reply(stranger, VerbWho, paidReq(stranger, 12, false), t0); ok {
		t.Fatal("a fourth ask in a minute answered")
	}
	if _, ok := n.Reply(stranger, VerbWho, paidReq(stranger, 12, false), t0.Add(time.Minute)); !ok {
		t.Fatal("the next minute silent")
	}
	if len(n.asks) != 1 {
		t.Fatal("old minutes kept:", len(n.asks))
	}

	other := "200:dddd::1"
	r, ok := n.Reply(other, VerbCard, paidReq(other, 12, false), t0)
	if !ok || string(r) != "CARD {}\n" {
		t.Fatalf("a stranger's card by default: %q", r)
	}
	n.StrangerCard = func() card.Card { return card.Card{Name: card.Plain("S.")} }
	r, _ = n.Reply(other, VerbCard, paidReq(other, 12, false), t0)
	if string(r) != "CARD {\"name\":\"S.\"}\n" {
		t.Fatalf("the card strangers see: %q", r)
	}

	n.Bits = 0
	if a := iam(t)(n.Reply("200:eeee::1", VerbWho, []byte(`{}`), t0)); a.Work != nil || a.Name == "" {
		t.Fatal("work asked with Bits 0")
	}

	for name, set := range map[string]func(*Node){
		"ghost":         func(n *Node) { n.Ghost = func() bool { return true } },
		"contacts only": func(n *Node) { n.ContactsOnly = func() bool { return true } },
	} {
		n := person()
		set(n)
		if _, ok := n.Reply(stranger, VerbWho, paidReq(stranger, 12, false), t0); ok {
			t.Error(name, "answered a stranger")
		}
		if _, ok := n.Reply(friend, VerbWho, []byte(`{}`), t0); !ok {
			t.Error(name, "silent to a contact")
		}
	}
}

func TestNodeService(t *testing.T) {
	n := &Node{Self: nodeAddr, Answer: full, Card: func() card.Card { return card.Card{Kind: card.Service, API: "wake"} },
		Service: true, Bits: 20, Contact: func(string) bool { panic("asked") }}
	for range 5 {
		a := iam(t)(n.Reply(stranger, VerbWho, []byte(`{}`), t0))
		if a.Work != nil || a.Card == "" || a.API["voice"].State != Ready {
			t.Fatalf("service: %+v", a)
		}
	}
	if r, ok := n.Reply(stranger, VerbCard, []byte(`{}`), t0); !ok || !strings.Contains(string(r), `"api":"wake"`) {
		t.Fatalf("service card: %q", r)
	}
}

func TestNodeRefuses(t *testing.T) {
	n := person()
	for name, c := range map[string]struct {
		verb string
		rest []byte
	}{
		"other verb": {"PING", []byte(`{}`)},
		"bad json":   {VerbWho, []byte(`{`)},
		"too long":   {VerbWho, make([]byte, MaxRequest+1)},
	} {
		if _, ok := n.Reply(friend, c.verb, c.rest, t0); ok {
			t.Error(name)
		}
	}
}

// serve answers on a pipe as a node does: one line each way.
func serve(n *Node, asker string, now time.Time) func(context.Context, string) (net.Conn, error) {
	return func(ctx context.Context, node string) (net.Conn, error) {
		c, s := net.Pipe()
		go func() {
			defer s.Close()
			v, rest, err := ReadLine(s, MaxRequest+len(VerbCard)+2)
			if err != nil {
				return
			}
			if r, ok := n.Reply(asker, v, rest, now); ok {
				s.Write(r)
			}
		}()
		return c, nil
	}
}

func asker(addr string, dial func(context.Context, string) (net.Conn, error)) *Asker {
	return &Asker{Self: Request{Name: "say-ios", Proto: 25, Min: 24, App: "3.1.0"}, Me: addr, Dial: dial,
		Now: func() time.Time { return t0 }}
}

func TestAsk(t *testing.T) {
	ctx := context.Background()
	n := person()

	a, err := asker(friend, serve(n, friend, t0)).Ask(ctx, nodeAddr, false, true)
	if err != nil || a.Card != me.Hash() || a.API["voice"].UI == nil {
		t.Fatal("a contact's ask:", a, err)
	}
	c, err := asker(friend, serve(n, friend, t0)).Card(ctx, nodeAddr, false)
	if err != nil || c.Hash() != me.Hash() {
		t.Fatal("a contact's card:", err)
	}

	// A stranger without work is told, pays and asks again; the work is used again.
	s := asker(stranger, serve(n, stranger, t0))
	if a, err = s.Ask(ctx, nodeAddr, false, false); err != nil || a.Name != "say-gui" || a.API["voice"].State != "" {
		t.Fatal("a stranger's ask:", a, err)
	}
	first := s.works[nodeAddr]
	if c, err = s.Card(ctx, nodeAddr, false); err != nil || !c.Empty() || s.works[nodeAddr] != first {
		t.Fatal("the work done again, or a card:", err)
	}
	// Two minutes on the work is done anew, and old works dropped.
	s.works["200:ffff::1"] = paid{bits: 12, minute: work.Minute(t0) - 5}
	s.Now = func() time.Time { return t0.Add(2 * time.Minute) }
	s.Dial = serve(person(), stranger, t0.Add(2*time.Minute))
	if _, err = s.Ask(ctx, nodeAddr, true, false); err != nil || s.works[nodeAddr] == first || len(s.works) != 1 {
		t.Fatal("old work:", err, len(s.works))
	}

	// A stranger to a node asking more than this asker sends at first.
	hard := person()
	hard.Bits = work.Bits + 1
	if _, err = asker(stranger, serve(hard, stranger, t0)).Ask(ctx, nodeAddr, true, false); err != nil {
		t.Fatal("more work:", err)
	}
	hard.Bits = work.MaxBits + 1
	if _, err = asker(stranger, serve(hard, stranger, t0)).Ask(ctx, nodeAddr, false, false); !errors.Is(err, ErrTooHard) {
		t.Fatal("too hard:", err)
	}

	quiet := person()
	quiet.ContactsOnly = func() bool { return true }
	if _, err = asker(stranger, serve(quiet, stranger, t0)).Ask(ctx, nodeAddr, true, false); !errors.Is(err, ErrSilent) {
		t.Fatal("silent:", err)
	}
	ask := &Asker{Me: stranger, Dial: serve(person(), stranger, time.Now())}
	if _, err = ask.Ask(ctx, nodeAddr, true, false); err != nil { // the clock of now
		t.Fatal("an ask on time.Now:", err)
	}
}

// scripted answers each connection with the next line of lines.
func scripted(lines ...string) func(context.Context, string) (net.Conn, error) {
	i := 0
	return func(ctx context.Context, node string) (net.Conn, error) {
		c, s := net.Pipe()
		l := lines[i]
		i++
		go func() {
			defer s.Close()
			ReadLine(s, MaxRequest)
			io.WriteString(s, l)
		}()
		return c, nil
	}
}

func TestAskBad(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	for name, c := range map[string]struct {
		lines []string
		card  bool
		want  error
	}{
		"old":              {[]string{"INCOMPATIBLE say\t24\n"}, false, (*OldError)(nil)},
		"not IAM":          {[]string{"PONG 3.0 24\n"}, false, ErrBad},
		"bad IAM":          {[]string{"IAM {\n"}, false, ErrBad},
		"empty IAM":        {[]string{"IAM {}\n"}, false, ErrBad},
		"paid, asked same": {[]string{"IAM {\"work\":{\"bits\":8}}\n", "IAM {\"work\":{\"bits\":8}}\n"}, false, ErrBad},
		"card: bad IAM":    {[]string{"IAM {}\n"}, true, ErrBad},
		"card: not CARD":   {[]string{"PONG\n"}, true, ErrBad},
		"card: bad card":   {[]string{"CARD [\n"}, true, ErrBad},
		"card: work":       {[]string{"IAM {\"work\":{\"bits\":8}}\n", "CARD {}\n"}, true, nil},
	} {
		a := asker(stranger, scripted(c.lines...))
		var err error
		if c.card {
			_, err = a.Card(ctx, nodeAddr, false)
		} else {
			_, err = a.Ask(ctx, nodeAddr, false, false)
		}
		var old *OldError
		switch {
		case c.want == (*OldError)(nil) && errors.As(err, &old):
			if !strings.Contains(old.Error(), "24") {
				t.Error(name, old)
			}
		case c.want != (*OldError)(nil) && errors.Is(err, c.want):
		default:
			t.Errorf("%s: %v", name, err)
		}
	}

	dialErr := errors.New("no route")
	a := asker(stranger, func(context.Context, string) (net.Conn, error) { return nil, dialErr })
	if _, err := a.Ask(ctx, nodeAddr, false, false); !errors.Is(err, dialErr) {
		t.Fatal("dial:", err)
	}
	a = asker(stranger, func(context.Context, string) (net.Conn, error) {
		c, s := net.Pipe()
		s.Close()
		return c, nil
	})
	if _, err := a.Ask(ctx, nodeAddr, false, false); err == nil || errors.Is(err, ErrSilent) {
		t.Fatal("write to a closed pipe:", err)
	}
}
