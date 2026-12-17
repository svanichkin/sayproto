package who

import (
	"encoding/json"
	"sync"
	"time"

	"github.com/svanichkin/sayproto/card"
	"github.com/svanichkin/sayproto/work"
)

// Node answers WHO and CARD (docs/asking.md §7). The functions are asked
// at each request, so that states, settings and contacts are those of now.
type Node struct {
	Self    string        // the node's own address: what work is bound to
	Answer  func() Answer // the full answer: states, screens, the card's hash left to Node
	Card    func() card.Card
	Contact func(addr string) bool

	// Bits is the work asked of strangers; 0 asks none.
	Bits int
	// Service: a service hides nothing: everyone gets everything.
	Service bool
	// Ghost: contacts get everything but the card, strangers nothing.
	Ghost func() bool
	// ContactsOnly: strangers get nothing, as if no Say were here.
	ContactsOnly func() bool
	// StrangerCard is what the person lets strangers see; nil: nothing.
	StrangerCard func() card.Card

	mu    sync.Mutex
	asks  map[string]asked
	swept int64
}

type asked struct {
	minute int64
	n      int
}

// Reply answers one line from asker (the stream's address): the line to
// send back, or ok false to close without one. A line that is neither WHO
// nor CARD is not for Node: ok false too, the caller dispatches first.
func (n *Node) Reply(asker string, verb string, rest []byte, now time.Time) (reply []byte, ok bool) {
	if verb != VerbWho && verb != VerbCard || len(rest) > MaxRequest {
		return nil, false
	}
	var r Request
	if json.Unmarshal(rest, &r) != nil {
		return nil, false
	}
	contact := !n.Service && n.Contact != nil && n.Contact(asker)
	ghost := !n.Service && n.Ghost != nil && n.Ghost()
	switch {
	case n.Service, contact:
	case ghost, n.ContactsOnly != nil && n.ContactsOnly():
		return nil, false
	case n.Bits > 0 && !work.Check(asker, work.Subject(n.Self), r.Minute, r.Nonce, now, n.Bits):
		return Line(VerbIam, Answer{Work: &Work{Bits: n.Bits}}), true // costs a line: not counted
	case !n.allow(asker, now):
		return nil, false
	}

	if verb == VerbCard {
		var c card.Card
		switch {
		case ghost:
			return nil, false
		case n.Service, contact:
			c = n.Card()
		case n.StrangerCard != nil:
			c = n.StrangerCard()
		}
		return Line(VerbCard, c), true
	}

	a := n.Answer()
	if !r.UI {
		a = a.withoutUI()
	}
	switch {
	case n.Service, contact && !ghost:
		a.Card = n.Card().Hash()
	case contact: // ghost
		a.Card = ""
	default:
		a = a.stranger()
	}
	return Line(VerbIam, a), true
}

// allow counts a stranger's ask: at most PerMinute a minute.
func (n *Node) allow(asker string, now time.Time) bool {
	m := work.Minute(now)
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.asks == nil {
		n.asks = map[string]asked{}
	}
	if m != n.swept {
		for k, a := range n.asks {
			if a.minute != m {
				delete(n.asks, k)
			}
		}
		n.swept = m
	}
	a := n.asks[asker]
	if a.minute != m {
		a = asked{minute: m}
	}
	a.n++
	n.asks[asker] = a
	return a.n <= PerMinute
}
