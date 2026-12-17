package who

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"sync"
	"time"

	"github.com/svanichkin/sayproto/card"
	"github.com/svanichkin/sayproto/work"
)

// Errors of an ask.
var (
	ErrSilent  = errors.New("who: no answer")                  // closed with no line: not there, or not answering us
	ErrTooHard = errors.New("who: the work asked is too much") // over work.MaxBits
	ErrBad     = errors.New("who: a bad answer")
)

// OldError is a person's Say of protocol ≤ 24: it answered INCOMPATIBLE.
type OldError struct{ Line string }

func (e *OldError) Error() string { return "who: an older Say: " + e.Line }

// Asker asks nodes. Self is our program: name, proto, min, app.
type Asker struct {
	Self Request
	Me   string                                                   // our address: what work is bound to
	Dial func(ctx context.Context, node string) (net.Conn, error) // to the node's Say port
	Now  func() time.Time                                         // nil: time.Now

	mu    sync.Mutex
	works map[string]paid
}

type paid struct {
	bits   int
	minute int64
	nonce  uint64
}

func (a *Asker) now() time.Time {
	if a.Now != nil {
		return a.Now()
	}
	return time.Now()
}

// Ask asks node WHO. pay sends work at once (an address not in our
// contacts); without it, work is done only if the node asks for it. ui
// asks the APIs' screens.
func (a *Asker) Ask(ctx context.Context, node string, pay, ui bool) (Answer, error) {
	r := a.Self
	r.UI = ui
	var ans Answer
	err := a.exchange(ctx, node, VerbWho, r, pay, func(verb string, rest []byte) (*Work, error) {
		if verb == VerbOld {
			return nil, &OldError{Line: string(rest)}
		}
		ans = Answer{}
		if verb != VerbIam || json.Unmarshal(rest, &ans) != nil || ans.Check() != nil {
			return nil, ErrBad
		}
		return ans.Work, nil
	})
	return ans, err
}

// Card asks node its card: what it gives us.
func (a *Asker) Card(ctx context.Context, node string, pay bool) (card.Card, error) {
	var c card.Card
	err := a.exchange(ctx, node, VerbCard, Request{}, pay, func(verb string, rest []byte) (*Work, error) {
		if verb == VerbIam {
			var w Answer
			if json.Unmarshal(rest, &w) != nil || w.Work == nil {
				return nil, ErrBad
			}
			return w.Work, nil
		}
		var err error
		if verb != VerbCard {
			return nil, ErrBad
		}
		if c, err = card.Parse(rest); err != nil {
			return nil, ErrBad
		}
		return nil, nil
	})
	return c, err
}

// exchange sends r, with work if pay or once asked, and reads the answer
// with read, which gives the work asked, if that is the answer.
func (a *Asker) exchange(ctx context.Context, node, verb string, r Request, pay bool, read func(string, []byte) (*Work, error)) error {
	bits := 0
	if pay {
		bits = work.Bits
	}
	for try := 0; ; try++ {
		if bits > 0 {
			r.Minute, r.Nonce = a.work(node, bits)
		}
		v, rest, err := a.once(ctx, node, Line(verb, r))
		if err != nil {
			return err
		}
		w, err := read(v, rest)
		if err != nil || w == nil {
			return err
		}
		switch {
		case w.Bits > work.MaxBits:
			return ErrTooHard
		case try > 0 && w.Bits <= bits:
			return ErrBad // asked again for what was paid
		}
		bits = w.Bits
	}
}

// work is work for node of at least bits: done once, used again while its
// minute holds.
func (a *Asker) work(node string, bits int) (int64, uint64) {
	now := a.now()
	a.mu.Lock()
	p, ok := a.works[node]
	a.mu.Unlock()
	if ok && p.bits >= bits && work.Check(a.Me, work.Subject(node), p.minute, p.nonce, now, bits) {
		return p.minute, p.nonce
	}
	m, nonce := work.Find(a.Me, work.Subject(node), now, bits)
	a.mu.Lock()
	if a.works == nil {
		a.works = map[string]paid{}
	}
	for k, p := range a.works { // kept only while it may be used
		if work.Minute(now)-p.minute > 1 {
			delete(a.works, k)
		}
	}
	a.works[node] = paid{bits: bits, minute: m, nonce: nonce}
	a.mu.Unlock()
	return m, nonce
}

// once is one exchange on a connection of its own.
func (a *Asker) once(ctx context.Context, node string, line []byte) (string, []byte, error) {
	c, err := a.Dial(ctx, node)
	if err != nil {
		return "", nil, err
	}
	defer c.Close()
	deadline := a.now().Add(AnswerWait)
	if d, ok := ctx.Deadline(); ok && d.Before(deadline) {
		deadline = d
	}
	c.SetDeadline(deadline)
	if _, err := c.Write(line); err != nil {
		return "", nil, err
	}
	v, rest, err := ReadLine(c, MaxAnswer+len(VerbCard)+2)
	if err != nil {
		return "", nil, ErrSilent
	}
	return v, rest, nil
}
