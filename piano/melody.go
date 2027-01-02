package piano

import (
	"strings"
	"time"
)

// Song is a nursery tune, its notes' MIDI pitches in order.
type Song []int

// song reads a tune written as Notes names notes, such as "C4 C4 G4".
func song(notes string) Song {
	var s Song
	for _, n := range strings.Fields(notes) {
		s = append(s, midi(n))
	}
	return s
}

// Songs are the tunes the magic melody plays, one after another: old
// nursery songs, all in the public domain, from C3 to C5 around middle C.
var Songs = []Song{
	// Twinkle, Twinkle, Little Star
	song("C4 C4 G4 G4 A4 A4 G4 F4 F4 E4 E4 D4 D4 C4 G4 G4 F4 F4 E4 E4 D4 G4 G4 F4 F4 E4 E4 D4 C4 C4 G4 G4 A4 A4 G4 F4 F4 E4 E4 D4 D4 C4"),
	// Mary Had a Little Lamb
	song("E4 D4 C4 D4 E4 E4 E4 D4 D4 D4 E4 G4 G4 E4 D4 C4 D4 E4 E4 E4 E4 D4 D4 E4 D4 C4"),
	// Ode to Joy
	song("E4 E4 F4 G4 G4 F4 E4 D4 C4 C4 D4 E4 E4 D4 D4 E4 E4 F4 G4 G4 F4 E4 D4 C4 C4 D4 E4 D4 C4 C4"),
	// London Bridge Is Falling Down
	song("G4 A4 G4 F4 E4 F4 G4 D4 E4 F4 E4 F4 G4 G4 A4 G4 F4 E4 F4 G4 D4 G4 E4 C4"),
	// Row, Row, Row Your Boat
	song("C4 C4 C4 D4 E4 E4 D4 E4 F4 G4 C5 C5 C5 G4 G4 G4 E4 E4 E4 C4 C4 C4 G4 F4 E4 D4 C4"),
	// Frère Jacques
	song("C4 D4 E4 C4 C4 D4 E4 C4 E4 F4 G4 E4 F4 G4 G4 A4 G4 F4 E4 C4 G4 A4 G4 F4 E4 C4 C4 G3 C4 C4 G3 C4"),
}

// MelodyPause is how long the baby may stop before the tune starts over
// from its top: after a pause the next press begins the song again, so
// parents hear it whole.
const MelodyPause = 8 * time.Second

// Melody is the magic melody: whatever is pressed, each press plays the
// next note of a nursery song, so a baby mashing plays a tune. At a song's
// end the next one begins.
type Melody struct {
	song, pos int
	last      time.Time
}

// Next is the pitch a press at now plays, moving the tune on a note.
func (m *Melody) Next(now time.Time) int {
	if !m.last.IsZero() && now.Sub(m.last) > MelodyPause {
		m.pos = 0
	}
	m.last = now
	s := Songs[m.song]
	p := s[m.pos]
	if m.pos++; m.pos == len(s) {
		m.song, m.pos = (m.song+1)%len(Songs), 0
	}
	return p
}
