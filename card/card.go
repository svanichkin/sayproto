// Package card is a node's card on the wire: JSON, data for showing the
// node (a person or a service), which each program draws as it likes.
// Contacts kept on disk may stay vCard; what goes between nodes is this.
// A node gives its card's hash in IAM, and the card itself only when asked
// (CARD), so that pictures do not ride on every knock.
package card

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"slices"
)

// Limits.
const (
	MaxPhoto = 32 << 10 // a picture, JPEG
	MaxSize  = 64 << 10 // the whole card, as JSON
)

// Kinds.
const (
	Person  = "person"
	Service = "service"
)

// Card is a node's card. The zero Card is the empty one: what a node gives
// to those it shows nothing.
type Card struct {
	Kind    string   `json:"kind,omitempty"`
	Name    Text     `json:"name,omitempty"`
	Photo   []byte   `json:"photo,omitempty"` // JPEG; a service's: its icon
	Note    Text     `json:"note,omitempty"`
	Devices []Device `json:"devices,omitempty"` // a person's
	API     string   `json:"api,omitempty"`     // a service's: the API it is for (voip, wallet, wake…)
}

// Device is one of a person's devices.
type Device struct {
	Label   string `json:"label,omitempty"`
	Address string `json:"address"`
}

// Text is a text in one language, or in several by language code ("ru",
// "en", "zh-Hant"…). On the wire one is a string, several an object.
type Text map[string]string

// Plain is a text in no language in particular.
func Plain(s string) Text {
	if s == "" {
		return nil
	}
	return Text{"": s}
}

// In is the text in lang: that language's, else the plain one, else
// English, else the first by code.
func (t Text) In(lang string) string {
	for _, k := range []string{lang, "", "en"} {
		if s, ok := t[k]; ok {
			return s
		}
	}
	keys := make([]string, 0, len(t))
	for k := range t {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	if len(keys) == 0 {
		return ""
	}
	return t[keys[0]]
}

// MarshalJSON writes a plain text as a string, others as an object.
func (t Text) MarshalJSON() ([]byte, error) {
	if s, ok := t[""]; ok && len(t) == 1 {
		return json.Marshal(s)
	}
	return json.Marshal(map[string]string(t))
}

// UnmarshalJSON reads a string or an object.
func (t *Text) UnmarshalJSON(b []byte) error {
	var s string
	if json.Unmarshal(b, &s) == nil {
		*t = Plain(s)
		return nil
	}
	var m map[string]string
	if err := json.Unmarshal(b, &m); err != nil {
		return errors.New("card: a text is a string or an object of strings")
	}
	*t = m
	return nil
}

// Empty reports whether the card shows nothing.
func (c Card) Empty() bool {
	return c.Kind == "" && len(c.Name) == 0 && len(c.Photo) == 0 && len(c.Note) == 0 && len(c.Devices) == 0 && c.API == ""
}

// JSON is the card on the wire.
func (c Card) JSON() []byte {
	b, _ := json.Marshal(c) // nothing in a Card fails to marshal
	return b
}

// Hash is the card's hash as IAM gives it: the first 16 hex digits of
// SHA-256 of its JSON; "" for the empty card.
func (c Card) Hash() string {
	if c.Empty() {
		return ""
	}
	h := sha256.Sum256(c.JSON())
	return hex.EncodeToString(h[:8])
}

// Check reports what is wrong with a card to give: too large a picture or
// card, an unknown kind, a device with no address.
func (c Card) Check() error {
	switch {
	case c.Kind != "" && c.Kind != Person && c.Kind != Service:
		return errors.New("card: kind is person or service")
	case len(c.Photo) > MaxPhoto:
		return errors.New("card: the picture is over 32 KiB")
	case len(c.JSON()) > MaxSize:
		return errors.New("card: over 64 KiB")
	}
	for _, d := range c.Devices {
		if d.Address == "" {
			return errors.New("card: a device with no address")
		}
	}
	return nil
}

// Parse reads a card: at most MaxSize, unknown keys ignored.
func Parse(b []byte) (Card, error) {
	if len(b) > MaxSize {
		return Card{}, errors.New("card: over 64 KiB")
	}
	var c Card
	if err := json.Unmarshal(b, &c); err != nil {
		return Card{}, err
	}
	return c, nil
}
