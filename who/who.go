// Package who is WHO: asking a node whether it is there, what program it
// runs and what it can do, before any call (docs/asking.md).
//
//	→ WHO <request JSON>\n
//	← IAM <answer JSON>\n          or IAM {"work":{"bits":n}}\n, or closed
//	→ CARD <request JSON>\n
//	← CARD <card JSON>\n
//
// One exchange per connection. The node answers by the asker's address,
// which Yggdrasil proves: contacts get everything, strangers the program
// alone and only for work, the rest silence.
package who

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"time"
)

// Proto is the protocol WHO came with.
const Proto = 25

// Limits and waits.
const (
	MaxRequest = 4 << 10  // a request line
	MaxAnswer  = 64 << 10 // an answer line
	ReadWait   = 10 * time.Second
	AnswerWait = 5 * time.Second
	PerMinute  = 3 // a stranger's asks a minute, past which the node is silent
)

// Verbs.
const (
	VerbWho  = "WHO"
	VerbIam  = "IAM"
	VerbCard = "CARD"
	VerbOld  = "INCOMPATIBLE" // a person's Say of protocol ≤ 24
)

// States of an API.
const (
	Ready = "ready"
	Busy  = "busy"
	Off   = "off"
	Down  = "down"
)

// Request is WHO's request, or CARD's (which needs only the work). It says
// nothing of the person asking.
type Request struct {
	Name   string `json:"name,omitempty"`
	Proto  int    `json:"proto,omitempty"`
	Min    int    `json:"min,omitempty"`
	App    string `json:"app,omitempty"`
	Minute int64  `json:"minute,omitempty"`
	Nonce  uint64 `json:"nonce,omitempty"`
	UI     bool   `json:"ui,omitempty"`
}

// Answer is IAM: who the node is and what it can do; or, alone, the work it
// asks (Work).
type Answer struct {
	Name  string         `json:"name,omitempty"`
	Proto int            `json:"proto,omitempty"`
	Min   int            `json:"min,omitempty"`
	App   string         `json:"app,omitempty"`
	API   map[string]API `json:"api,omitempty"`
	Card  string         `json:"card,omitempty"` // the card's hash
	Work  *Work          `json:"work,omitempty"`
}

// API is one of the node's APIs.
type API struct {
	V     int             `json:"v"`
	State string          `json:"state,omitempty"` // to contacts only
	UI    json.RawMessage `json:"ui,omitempty"`    // its screens, when asked
	Work  *Work           `json:"work,omitempty"`  // the work its requests carry
}

// Work is work asked: how many zero bits, and of which requests.
type Work struct {
	Bits int      `json:"bits"`
	Ops  []string `json:"ops,omitempty"`
}

// Can reports whether two nodes of these versions can talk.
func Can(a, b Answer) bool { return a.Proto >= b.Min && b.Proto >= a.Min }

// Ready reports whether the API is there and ready.
func (a Answer) Ready(api string) bool { return a.API[api].State == Ready }

// Check reports what is missing from an answer that is not a work demand.
func (a Answer) Check() error {
	switch {
	case a.Work != nil:
		return nil
	case a.Name == "" || a.Proto == 0 || a.App == "":
		return errors.New("who: an answer without name, proto or app")
	case a.API == nil:
		return errors.New("who: an answer without api")
	}
	return nil
}

// stranger is the answer with nothing personal: no states, no card.
func (a Answer) stranger() Answer {
	s := Answer{Name: a.Name, Proto: a.Proto, Min: a.Min, App: a.App, API: map[string]API{}}
	for k, v := range a.API {
		v.State = ""
		s.API[k] = v
	}
	return s
}

// withoutUI is the answer without the APIs' screens.
func (a Answer) withoutUI() Answer {
	a.API = maps.Clone(a.API)
	for k, v := range a.API {
		v.UI = nil
		a.API[k] = v
	}
	return a
}

// Line is one line of the exchange: the verb, a space, the JSON.
func Line(verb string, v any) []byte {
	b, _ := json.Marshal(v) // the package's types marshal
	return append(append([]byte(verb+" "), b...), '\n')
}

// ReadLine reads one line of at most max bytes, the newline included: its
// verb and the rest. It may read past the line: an exchange is one line
// each way.
func ReadLine(r io.Reader, max int) (verb string, rest []byte, err error) {
	line, err := bufio.NewReaderSize(r, max).ReadSlice('\n')
	if errors.Is(err, bufio.ErrBufferFull) {
		return "", nil, errors.New("who: line too long")
	}
	if err != nil {
		return "", nil, err
	}
	line = bytes.TrimRight(line, "\r\n")
	v, rest, _ := bytes.Cut(line, []byte(" "))
	return string(v), rest, nil
}
