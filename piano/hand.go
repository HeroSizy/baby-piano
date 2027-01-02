package piano

import "time"

// A whole hand pressed on the keys is many keys at once. Rather than a
// jumble of notes, the keys of one press that come within Gather of each
// other are one touch: the first plays at once, a second waits Gather for
// more, and the PalmKeys-th turns the touch into a soft chord on the first
// key's note. Keys pressed after that, while the hand rests and rolls on
// the keyboard, play nothing until it lifts for Settle.
const (
	Gather   = 30 * time.Millisecond
	PalmKeys = 3
	Settle   = 200 * time.Millisecond
)

// Touch is what a key just pressed is, of the hand pressing it.
type Touch int

const (
	// Alone starts a touch: it plays at once.
	Alone Touch = iota
	// Held is a second key: it plays when Due says so, unless a palm follows.
	Held
	// Palm is the key that makes the touch a whole hand: play the chord.
	Palm
	// Resting is a key of a palm already played: it plays nothing.
	Resting
)

// Hand tells single keys from a whole hand.
type Hand struct {
	last  time.Time
	keys  int
	palm  bool
	held  bool
	start bool
}

// Press says what a key pressed at now is.
func (h *Hand) Press(now time.Time) Touch {
	within := Gather
	if h.palm {
		within = Settle
	}
	if h.start && now.Sub(h.last) < within {
		h.last = now
		h.keys++
		switch {
		case h.palm:
			return Resting
		case h.keys >= PalmKeys:
			h.palm, h.held = true, false
			return Palm
		}
		h.held = true
		return Held
	}
	*h = Hand{last: now, keys: 1, start: true}
	return Alone
}

// Due reports whether a Held key should play at now: once Gather passed
// with no palm. It reports true once.
func (h *Hand) Due(now time.Time) bool {
	if !h.held || h.palm || now.Sub(h.last) < Gather {
		return false
	}
	h.held = false
	return true
}

// Chord is what a palm adds to pitch, already sounding: the third and
// fifth of the C major chord built on it and its octave, so any slap
// sounds like one gentle chord. The white keys make C major's own chords,
// B the G chord (B D G) rather than its harsh one; a black key makes a
// major chord.
func Chord(pitch int) []int {
	third, fifth := 4, 7
	switch pitch % 12 {
	case 2, 4, 9: // D, E, A: minor
		third = 3
	case 11: // B: G major over B
		third, fifth = 3, 8
	}
	return []int{pitch + third, pitch + fifth, pitch + 12}
}

// Harmony is a palm's chord under a tune's note: the chord of the note an
// octave below it, so the tune stays on top.
func Harmony(pitch int) []int {
	low := pitch - 12
	c := Chord(low)
	return []int{low, c[0], c[1]}
}
