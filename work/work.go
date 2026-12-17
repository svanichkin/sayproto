// Package work is what an ask costs the one asking, as Hashcash's stamps
// do: a number (the nonce) whose hash with the asker's address, what is
// asked and the minute begins with some zero bits. Some million hashes to
// find at 20 bits, one to check. A Yggdrasil address costs nothing to make,
// so a limit per address alone stops no one; work per ask does.
//
// The minute keeps work from being made ahead; the asker's address (the
// stream's, proven by Yggdrasil) from being made for someone else; the
// subject from being spent on another ask: the relay's op ("wake",
// "which"), or for WHO the node asked (Subject).
package work

import (
	"crypto/sha256"
	"encoding/binary"
	"math/bits"
	"math/rand/v2"
	"strconv"
	"sync"
	"time"
)

// Bits is the work Say and the relay ask by default.
const Bits = 20

// MaxBits is the most an asker pays: a node asking more is not answered
// (at 32 bits a phone would hash for minutes).
const MaxBits = 28

// Minute is a time's minute: unix seconds / 60.
func Minute(t time.Time) int64 { return t.Unix() / 60 }

// Subject is what a WHO's work is for: the node asked.
func Subject(node string) string { return "WHO|" + node }

// Hash is the hash work is found for:
// SHA-256(asker "|" subject "|" minute "|" nonce as 8 bytes big endian).
func Hash(asker, subject string, minute int64, nonce uint64) [32]byte {
	var n [8]byte
	binary.BigEndian.PutUint64(n[:], nonce)
	return sha256.Sum256([]byte(asker + "|" + subject + "|" + strconv.FormatInt(minute, 10) + "|" + string(n[:])))
}

// ZeroBits is how many zero bits h begins with.
func ZeroBits(h [32]byte) int {
	z := 0
	for _, b := range h {
		if b != 0 {
			return z + bits.LeadingZeros8(b)
		}
		z += 8
	}
	return z
}

// Find finds work of need bits for subject by asker now. The search starts
// at a random number: work may be taken once, and two asks of one minute
// need two.
func Find(asker, subject string, now time.Time, need int) (minute int64, nonce uint64) {
	m := Minute(now)
	for n := rand.Uint64(); ; n++ {
		if ZeroBits(Hash(asker, subject, m, n)) >= need {
			return m, n
		}
	}
}

// Check reports whether the work is right: of need bits, made this minute,
// the one before or the one after (the clocks differ).
func Check(asker, subject string, minute int64, nonce uint64, now time.Time, need int) bool {
	m := Minute(now)
	if minute < m-1 || minute > m+1 {
		return false
	}
	return ZeroBits(Hash(asker, subject, minute, nonce)) >= need
}

// Spent remembers the work taken, while its minute is still taken, so
// that each is taken once. The zero value is ready.
type Spent struct {
	mu    sync.Mutex
	taken map[int64]map[[32]byte]bool
}

// Take checks the work (Check) and takes it: false if wrong or taken
// before.
func (s *Spent) Take(asker, subject string, minute int64, nonce uint64, now time.Time, need int) bool {
	if !Check(asker, subject, minute, nonce, now, need) {
		return false
	}
	h := Hash(asker, subject, minute, nonce)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.taken == nil {
		s.taken = map[int64]map[[32]byte]bool{}
	}
	for old := range s.taken { // no longer taken: forgotten
		if old < Minute(now)-1 {
			delete(s.taken, old)
		}
	}
	if s.taken[minute][h] {
		return false
	}
	if s.taken[minute] == nil {
		s.taken[minute] = map[[32]byte]bool{}
	}
	s.taken[minute][h] = true
	return true
}

// Len is how many works are remembered.
func (s *Spent) Len() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for _, m := range s.taken {
		n += len(m)
	}
	return n
}
