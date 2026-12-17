package work

import (
	"encoding/hex"
	"testing"
	"time"
)

// The relay's and Say's hash (relay's work_test.go, saycore's
// network/relay): the same vector.
func TestVector(t *testing.T) {
	h := Hash("200:1::1", "wake", 29000000, 12345)
	if got := hex.EncodeToString(h[:]); got != "d05bf7151c543d6bca35aa12489ac281fe59427be1d0f9d74578e3bab78099f4" {
		t.Fatal(got)
	}
	if Subject("201::5") != "WHO|201::5" {
		t.Fatal(Subject("201::5"))
	}
}

func TestZeroBits(t *testing.T) {
	var h [32]byte
	if ZeroBits(h) != 256 {
		t.Fatal(ZeroBits(h))
	}
	h[2] = 0x10
	if ZeroBits(h) != 19 {
		t.Fatal(ZeroBits(h))
	}
}

func TestFindCheck(t *testing.T) {
	now := time.Now()
	m, n := Find("200::1", "wake", now, 12)
	if !Check("200::1", "wake", m, n, now, 12) {
		t.Fatal("found work refused")
	}
	if !Check("200::1", "wake", m, n, now.Add(time.Minute), 12) || !Check("200::1", "wake", m, n, now.Add(-time.Minute), 12) {
		t.Fatal("a minute either way refused")
	}
	if Check("200::1", "wake", m, n, now.Add(2*time.Minute), 12) || Check("200::1", "wake", m, n, now.Add(-2*time.Minute), 12) {
		t.Fatal("another minute taken")
	}
	if Check("200::2", "wake", m, n, now, 12) || Check("200::1", "which", m, n, now, 12) {
		t.Fatal("another's or another ask's work taken")
	}
	if Check("200::1", "wake", m, n, now, 64) {
		t.Fatal("too little work taken")
	}
	if _, n2 := Find("200::1", "wake", now, 12); n2 == n {
		t.Fatal("the same work twice")
	}
}

func TestSpent(t *testing.T) {
	var s Spent
	now := time.Now()
	m, n := Find("200::1", "wake", now, 8)
	if !s.Take("200::1", "wake", m, n, now, 8) {
		t.Fatal("good work refused")
	}
	if s.Take("200::1", "wake", m, n, now, 8) {
		t.Fatal("taken twice")
	}
	if s.Take("200::1", "wake", 0, 0, now, 8) {
		t.Fatal("no work taken")
	}
	if s.Len() != 1 {
		t.Fatal(s.Len())
	}
	later := now.Add(3 * time.Minute)
	m2, n2 := Find("200::1", "wake", later, 8)
	if !s.Take("200::1", "wake", m2, n2, later, 8) || s.Len() != 1 {
		t.Fatal("old work not forgotten:", s.Len())
	}
	m3, n3 := Find("200::1", "wake", later, 8)
	if m3 != m2 || !s.Take("200::1", "wake", m3, n3, later, 8) || s.Len() != 2 {
		t.Fatal("a second work of the minute:", s.Len())
	}
}
