package card

import (
	"bytes"
	"strings"
	"testing"
)

func TestText(t *testing.T) {
	if Plain("") != nil || Plain("Сергей").In("ru") != "Сергей" {
		t.Fatal("plain")
	}
	tx := Text{"ru": "Телефон", "en": "Phone", "de": "Telefon"}
	for lang, want := range map[string]string{"ru": "Телефон", "fr": "Phone", "de": "Telefon"} {
		if got := tx.In(lang); got != want {
			t.Fatalf("%s: %s", lang, got)
		}
	}
	if (Text{"ja": "電話", "de": "Telefon"}).In("fr") != "Telefon" || Text(nil).In("ru") != "" {
		t.Fatal("first by code")
	}
	b, _ := Plain("x").MarshalJSON()
	if string(b) != `"x"` {
		t.Fatal(string(b))
	}
	b, _ = Text{"ru": "x"}.MarshalJSON()
	if string(b) != `{"ru":"x"}` {
		t.Fatal(string(b))
	}
	var r Text
	if r.UnmarshalJSON([]byte(`"x"`)) != nil || r.In("") != "x" {
		t.Fatal("string read")
	}
	if r.UnmarshalJSON([]byte(`{"en":"y"}`)) != nil || r.In("en") != "y" {
		t.Fatal("object read")
	}
	if r.UnmarshalJSON([]byte(`5`)) == nil {
		t.Fatal("a number read as a text")
	}
}

func TestCard(t *testing.T) {
	var empty Card
	if !empty.Empty() || empty.Hash() != "" || string(empty.JSON()) != "{}" {
		t.Fatal("the empty card")
	}
	c := Card{Kind: Person, Name: Plain("Сергей"), Photo: []byte{0xff, 0xd8}, Note: Plain("hi"),
		Devices: []Device{{Label: "iPhone", Address: "201::1"}}}
	if c.Empty() || c.Check() != nil || len(c.Hash()) != 16 {
		t.Fatal("a good card", c.Check(), c.Hash())
	}
	back, err := Parse(c.JSON())
	if err != nil || back.Hash() != c.Hash() || !bytes.Equal(back.Photo, c.Photo) || back.Devices[0].Address != "201::1" {
		t.Fatal("read back:", err)
	}
	c2 := c
	c2.Note = Plain("other")
	if c2.Hash() == c.Hash() {
		t.Fatal("a changed card, the same hash")
	}
	if _, err := Parse([]byte(`{"kind":"person","name":"x","future":true}`)); err != nil {
		t.Fatal("unknown key refused:", err)
	}
	for name, bad := range map[string]Card{
		"kind":   {Kind: "robot"},
		"photo":  {Photo: make([]byte, MaxPhoto+1)},
		"size":   {Note: Plain(strings.Repeat("x", MaxSize))},
		"device": {Devices: []Device{{Label: "x"}}},
	} {
		if bad.Check() == nil {
			t.Errorf("%s: taken", name)
		}
	}
	if _, err := Parse(make([]byte, MaxSize+1)); err == nil {
		t.Fatal("too large read")
	}
	if _, err := Parse([]byte(`{`)); err == nil {
		t.Fatal("broken JSON read")
	}
	if (Card{API: "wake"}).Empty() {
		t.Fatal("a service's API alone is not empty")
	}
}
