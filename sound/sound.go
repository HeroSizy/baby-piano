// Package sound plays the piano's notes through NSGo's audio package.
package sound

import (
	"embed"
	"fmt"
	"math"
	"time"

	"github.com/nsgo-dev/nsgo/audio"
	"github.com/nsgo-dev/nsgo/core"

	"github.com/HeroSizy/baby-piano/piano"
)

//go:embed notes/*.wav toys/*.wav
var notes embed.FS

// Toy is one of the big keys' own sounds, sound/toys/<name>.wav.
type Toy int

const (
	// Drum is the space bar's soft hand drum.
	Drum Toy = iota
	// Bell is the return key's little bell.
	Bell
)

// Toys are the toys' files, by Toy, and how loud each plays beside the
// notes: the bell's pure tone carries more than its peak says.
var Toys = []struct {
	Name string
	Gain float32
}{{"drum", 1}, {"bell", 0.7}}

// chordGain and strum are how a palm's chord plays: each added note softer
// than a key's, one after another from the lowest, a harp's roll apart.
const (
	chordGain = 0.5
	strum     = 35 * time.Millisecond
)

// headroom scales every voice so that several notes ringing together stay
// below full scale: the samples peak at −3 dBFS, and the limiter lets up to
// piano.Burst start within a moment.
const headroom = 0.5

// Piano is the loaded notes, played with the parent's volume and the
// limiter's pace. Use it on the engine's goroutine, as every NSGo service.
type Piano struct {
	sounds  []*audio.Sound
	toys    []*audio.Sound
	limiter piano.Limiter
	volume  float32
	now     func() time.Time
}

// Load decodes every note of piano.Notes and every toy, and calls done with
// the piano, or with the first error; a platform that plays no audio fails
// with audio.Unavailable.
func Load(cx *core.Scope, volume float32, done func(*Piano, error)) {
	p := &Piano{sounds: make([]*audio.Sound, len(piano.Notes)), toys: make([]*audio.Sound, len(Toys)), volume: volume, now: cx.Now}
	samples := append(Samples(), ToySamples()...)
	pending, failed := len(samples), false
	for i, data := range samples {
		name, slot := piano.Notes[min(i, len(piano.Notes)-1)], &p.sounds[min(i, len(piano.Notes)-1)]
		if t := i - len(piano.Notes); t >= 0 {
			name, slot = Toys[t].Name, &p.toys[t]
		}
		audio.LoadSound(cx, audio.Source{Data: data}, func(s *audio.Sound, err error) {
			if failed {
				return
			}
			if err != nil {
				failed = true
				p.Close()
				done(nil, fmt.Errorf("note %s: %w", name, err))
				return
			}
			*slot = s
			if pending--; pending == 0 {
				done(p, nil)
			}
		})
	}
}

// Play sounds MIDI pitch pitch from the nearest sample, played up to a
// semitone faster or slower, and reports whether it sounded: false while
// the limiter holds notes back.
func (p *Piano) Play(pitch int) bool {
	if !p.limiter.Allow(p.now()) {
		return false
	}
	p.note(pitch, 1, time.Time{})
	return true
}

// PlayChord sounds pitches softly, rolled from the first, as the one note
// the limiter counts, and reports whether they sounded.
func (p *Piano) PlayChord(pitches []int) bool {
	now := p.now()
	if !p.limiter.Allow(now) {
		return false
	}
	for k, pitch := range pitches {
		p.note(pitch, chordGain, now.Add(time.Duration(k+1)*strum))
	}
	return true
}

// PlayToy sounds toy t, counted by the limiter as a note, and reports
// whether it sounded.
func (p *Piano) PlayToy(t Toy) bool {
	if !p.limiter.Allow(p.now()) {
		return false
	}
	p.toys[t].Play(audio.Voice{Volume: p.volume * headroom * Toys[t].Gain})
	return true
}

// note plays MIDI pitch pitch at gain times the parent's volume, at at or
// at once.
func (p *Piano) note(pitch int, gain float32, at time.Time) {
	i, semitones := piano.Sample(pitch)
	v := audio.Voice{
		Volume:  p.volume * headroom * gain * piano.PitchGain(pitch),
		Rate:    float32(math.Pow(2, float64(semitones)/12)),
		StartAt: at,
	}
	if !at.IsZero() {
		v.FadeIn = 12 * time.Millisecond // a roll's notes come in softly
	}
	p.sounds[i].Play(v)
}

// SetVolume sets the parent's volume, from 0.05 to 0.9, for notes played from now on.
func (p *Piano) SetVolume(v float32) { p.volume = min(max(v, 0.05), 0.9) }

// Pause holds every note back for d, as after the output device changed to
// one that may be louder.
func (p *Piano) Pause(d time.Duration) { p.limiter.Mute(p.now().Add(d)) }

// Close frees the notes.
func (p *Piano) Close() {
	for _, s := range append(p.sounds, p.toys...) {
		if s != nil {
			s.Close()
		}
	}
}

// Samples are the notes' WAV files, in piano.Notes' order.
func Samples() [][]byte {
	samples := make([][]byte, len(piano.Notes))
	for i, name := range piano.Notes {
		data, err := notes.ReadFile("notes/" + name + ".wav")
		if err != nil {
			panic(err) // embedded at build time
		}
		samples[i] = data
	}
	return samples
}

// ToySamples are the toys' WAV files, in Toys' order.
func ToySamples() [][]byte {
	samples := make([][]byte, len(Toys))
	for i, t := range Toys {
		data, err := notes.ReadFile("toys/" + t.Name + ".wav")
		if err != nil {
			panic(err) // embedded at build time
		}
		samples[i] = data
	}
	return samples
}
