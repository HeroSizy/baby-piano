package main

import (
	"github.com/HeroSizy/baby-piano/piano"
	"github.com/HeroSizy/baby-piano/sound"
)

// hit plays note i of the parents' scale as a key, a touch key or a click
// pressed: one key its note, or with the magic melody on the tune's next
// note; a whole hand one soft chord. It reports whether the press shows,
// with a glow or a firework: not for the keys of a hand already played.
func (a *app) hit(i int) bool {
	p := a.piano.GetUntracked()
	if p == nil {
		return false
	}
	magic := a.magic()
	switch a.hand.Press(a.cx.Now()) {
	case piano.Alone:
		a.handRoot = a.scale().Pitch(i)
		if magic {
			a.handRoot = a.melody.Next(a.cx.Now())
		}
		return p.Play(a.handRoot)
	case piano.Held:
		// A second key waits to see whether a whole hand follows; with the
		// tune, two keys together are still one note of it.
		if !magic {
			pitch := a.scale().Pitch(i)
			a.cx.AfterFunc(piano.Gather, func() {
				if a.hand.Due(a.cx.Now()) {
					p.Play(pitch)
				}
			})
		}
		return true
	case piano.Palm:
		chord := piano.Chord(a.handRoot)
		if magic {
			chord = piano.Harmony(a.handRoot)
		}
		return p.PlayChord(chord)
	}
	return false
}

// magic is whether the parents turned the magic melody on, read without
// tracking it.
func (a *app) magic() bool { return a.settings.magic.GetUntracked() }

// toys are the big keys' own sounds: the space bar a drum, return a bell.
var toys = map[string]sound.Toy{"space": sound.Drum, "enter": sound.Bell, "kpenter": sound.Bell}

// toy plays the big key named name's sound, if it has one, and reports
// whether it is one.
func (a *app) toy(name string) (isToy, sounded bool) {
	t, ok := toys[name]
	if !ok {
		return false, false
	}
	p := a.piano.GetUntracked()
	return true, p != nil && p.PlayToy(t)
}
