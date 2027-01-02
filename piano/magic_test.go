package piano

import (
	"slices"
	"testing"
	"time"
)

func TestHandTellsAKeyFromAPalm(t *testing.T) {
	var h Hand
	t0 := time.Unix(0, 0)
	at := func(ms int) time.Time { return t0.Add(time.Duration(ms) * time.Millisecond) }
	steps := []struct {
		ms   int
		want Touch
	}{
		{0, Alone}, {10, Held}, {20, Palm}, {25, Resting}, {150, Resting}, // a palm, resting
		{400, Alone}, {420, Held}, // two keys together
		{600, Alone}, {700, Alone}, // mashing, one hand then the other
	}
	for _, s := range steps {
		if got := h.Press(at(s.ms)); got != s.want {
			t.Errorf("%d ms: %v, want %v", s.ms, got, s.want)
		}
		if s.ms == 420 {
			if h.Due(at(430)) {
				t.Error("a held key is due before the gather ends")
			}
			if !h.Due(at(450)) || h.Due(at(460)) {
				t.Error("a held key is not due once, after the gather")
			}
		}
	}
	h = Hand{}
	h.Press(at(0))
	h.Press(at(10))
	h.Press(at(20))
	if h.Due(at(100)) {
		t.Error("a palm's held key plays besides its chord")
	}
}

func TestChordsAreCMajors(t *testing.T) {
	cMajor := []int{0, 2, 4, 5, 7, 9, 11}
	for p := 36; p < 96; p++ {
		c := Chord(p)
		if len(c) != 3 || c[2] != p+12 {
			t.Errorf("%s: chord %v", NoteName(p), c)
		}
		if !slices.Contains(cMajor, p%12) {
			continue
		}
		for _, q := range c {
			if !slices.Contains(cMajor, q%12) {
				t.Errorf("%s's chord has %s, out of C major", NoteName(p), NoteName(q))
			}
		}
	}
	if got := Harmony(67); !slices.Equal(got, []int{55, 59, 62}) {
		t.Errorf("harmony under G4: %v, want G3 B3 D4", got)
	}
}

func TestSongsPlayAndGoRound(t *testing.T) {
	for i, s := range Songs {
		for _, p := range s {
			if _, semis := Sample(p); semis < -1 || semis > 1 {
				t.Errorf("song %d: %s is %d semitones from its sample", i, NoteName(p), semis)
			}
		}
	}
	var m Melody
	now := time.Unix(0, 0)
	var first []int
	for range len(Songs[0]) + 2 {
		now = now.Add(time.Second)
		first = append(first, m.Next(now))
	}
	if want := append(slices.Clone(Songs[0]), Songs[1][:2]...); !slices.Equal(first, want) {
		t.Errorf("the melody played %v, want the first song then the second", first)
	}
	if got := m.Next(now.Add(MelodyPause + time.Second)); got != Songs[1][0] {
		t.Errorf("after a pause the song went on at %s", NoteName(got))
	}
}
