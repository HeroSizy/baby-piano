package main

import (
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"

	"github.com/HeroSizy/baby-piano/kiosk"
	"github.com/HeroSizy/baby-piano/piano"
	"github.com/HeroSizy/baby-piano/sound"
)

// TestMain hands the main thread to the platform under nsgo test -target.
func TestMain(m *testing.M) { nsgotest.Main(m) }

// onMac runs the app as on a Mac, where it locks the keyboard.
var onMac = nsgotest.Environment(core.Environment{Audio: true, OS: core.OSMacOS, Idiom: core.IdiomDesktop})

// fakeKiosk stands in for the computer's kiosk, which would take the
// keyboard of whoever runs the tests.
type fakeKiosk struct {
	supported, started, entered, stopped bool
	opts                                 kiosk.Options
	onKey                                func(kiosk.Key)
	volume                               float32
	keyboard                             bool
}

func (f *fakeKiosk) Supported() bool   { return f.supported }
func (f *fakeKiosk) SecureInput() bool { return false }
func (f *fakeKiosk) Start(opts kiosk.Options, onKey func(kiosk.Key)) error {
	f.started, f.opts, f.onKey = true, opts, onKey
	return nil
}
func (f *fakeKiosk) Stop()                         { f.stopped = true }
func (f *fakeKiosk) Enter()                        { f.entered = true }
func (f *fakeKiosk) Front()                        {}
func (f *fakeKiosk) Keyboard() bool                { return f.keyboard }
func (f *fakeKiosk) Tick() bool                    { return false }
func (f *fakeKiosk) SystemVolume() (float32, bool) { return f.volume, true }

// start runs the app on k with every note decodable, a second long, as the
// platform would decode the embedded samples.
func start(t *testing.T, k *fakeKiosk, opts ...nsgotest.Option) *nsgotest.App {
	durations := map[string]time.Duration{}
	for _, data := range append(sound.Samples(), sound.ToySamples()...) {
		durations[string(data)] = time.Second
	}
	opts = append([]nsgotest.Option{nsgotest.Environment(core.Environment{Audio: true})}, opts...)
	opts = append(opts, func(a *nsgotest.App) { a.AudioDurations = durations })
	app := nsgotest.Start(t, newRoot(k), opts...)
	if len(app.Sounds) != len(piano.Notes)+len(sound.Toys) {
		t.Fatalf("%d sounds loaded, want %d notes and %d toys", len(app.Sounds), len(piano.Notes), len(sound.Toys))
	}
	return app
}

// plays counts each sound's playbacks, by index in piano.Notes, then the
// toys, by sound.Toy.
func plays(app *nsgotest.App) []int {
	n := make([]int, len(app.Sounds))
	for i, s := range app.Sounds {
		n[i] = len(s.Plays)
	}
	return n
}

func total(n []int) (sum int) {
	for _, v := range n {
		sum += v
	}
	return sum
}

func TestTryItPlaysAChord(t *testing.T) {
	app := start(t, &fakeKiosk{supported: true}, onMac)
	app.Press("id:try")
	app.Advance(time.Second)
	if got := total(plays(app)); got != 4 {
		t.Errorf("Try it played %d notes, want 4", got)
	}
}

func TestComputerLocksAndKeysPlay(t *testing.T) {
	k := &fakeKiosk{supported: true, volume: 0.3}
	app := start(t, k, onMac)
	if app.Enabled("id:start") {
		t.Fatal("start is enabled without the Accessibility permission")
	}
	app.GrantPermission(core.PermissionAccessibility)
	app.Advance(time.Second) // the setup reads the permission again
	app.Press("id:start")
	if !k.started || !k.entered {
		t.Fatalf("start: lock %v, screens covered %v", k.started, k.entered)
	}
	if !app.Exists("id:corner") {
		t.Fatal("no parents' corner on the piano")
	}

	press := func(name, text string) {
		k.onKey(kiosk.Key{Name: name, Text: text})
		app.Settle()
	}
	press("a", "a")
	if n := plays(app); n[piano.NoteForKey("a")] != 1 || total(n) != 1 {
		t.Errorf("a key played %v", n)
	}

	// A slap of the whole hand plays one chord, not twenty notes: its
	// first key, and the chord's three notes over it.
	app.Advance(time.Second)
	before := total(plays(app))
	for _, name := range []string{"q", "w", "e", "r", "t", "y", "u", "i", "o", "p", "z", "x", "c", "v", "b", "n", "m", ",", ".", "/"} {
		k.onKey(kiosk.Key{Name: name})
	}
	app.Advance(time.Second)
	if got := total(plays(app)) - before; got != 4 {
		t.Errorf("a slap played %d notes, want 4", got)
	}

	for _, r := range "quitpiano" {
		press(piano.MacKeyName(0), string(r))
	}
	if !k.stopped || app.Quits != 0 {
		t.Errorf("quitpiano: keyboard given back %v, quits %d", k.stopped, app.Quits)
	}
	if !app.Exists("id:start") || app.Exists("id:corner") {
		t.Error("quitpiano did not go back to the setup")
	}

	// Started again, the lock takes the keyboard again and the word still ends it.
	k.started, k.stopped = false, false
	app.Press("id:start")
	if !k.started || !app.Exists("id:corner") {
		t.Fatal("the piano did not start a second time")
	}
	for _, r := range "quitpiano" {
		press(piano.MacKeyName(0), string(r))
	}
	if !k.stopped || !app.Exists("id:start") {
		t.Error("the second quitpiano did not go back to the setup")
	}
}

// Windows has no Accessibility setting: the setup neither asks for it nor
// keeps the piano from starting.
func TestWindowsStartsWithoutAccessibility(t *testing.T) {
	k := &fakeKiosk{supported: true, volume: 0.3}
	app := start(t, k, nsgotest.Environment(core.Environment{Audio: true, OS: core.OSWindows, Idiom: core.IdiomDesktop}))
	app.Advance(time.Second)
	if app.Exists("id:settings") {
		t.Fatal("Windows is sent to Accessibility settings")
	}
	if !app.Enabled("id:start") {
		t.Fatal("start is disabled on Windows")
	}
	app.Press("id:start")
	if !k.started || !k.entered {
		t.Fatalf("start: lock %v, screens covered %v", k.started, k.entered)
	}
}

func TestQuitIsRefusedWhilePlaying(t *testing.T) {
	k := &fakeKiosk{supported: true}
	app := start(t, k, onMac)
	app.GrantPermission(core.PermissionAccessibility)
	app.Advance(time.Second)
	app.Press("id:start")
	app.RequestQuit(false)
	if app.Quits != 0 {
		t.Error("Cmd+Q quit the playing piano")
	}
}

func TestTouchKeysPlayEveryFinger(t *testing.T) {
	app := start(t, &fakeKiosk{}, nsgotest.Size(400, 800))
	app.Press("id:start")
	if !app.Exists("id:corner") {
		t.Fatal("no piano")
	}
	// Five notes, an octave to a row, low at the bottom from C2 (note 5):
	// the second key of the middle row is E4, the last of the bottom A2.
	b := app.Find("id:keys").Bounds()
	w, h := b.Size.Width/5, b.Size.Height/5
	f1 := app.Touch("id:keys", core.Point{X: w * 1.5, Y: h * 2.5})
	f2 := app.Touch("id:keys", core.Point{X: w * 4.5, Y: h * 4.5})
	f1.Lift()
	f2.Lift()
	app.Advance(time.Second) // the second finger waits a moment for a whole hand
	n := plays(app)
	if n[16] != 1 || n[9] != 1 || total(n) != 2 {
		t.Errorf("two fingers played %v", n)
	}
}

func TestAKeyboardTradesTheKeysForTheScreen(t *testing.T) {
	k := &fakeKiosk{}
	app := start(t, k, nsgotest.Size(400, 800))
	app.Press("id:start")
	if !app.Exists("id:keys") {
		t.Fatal("no keys without a keyboard")
	}
	// The system reports a keyboard attached, and then gone.
	k.keyboard = true
	app.Advance(time.Second)
	if app.Exists("id:keys") {
		t.Error("the keys stayed with a keyboard attached")
	}
	app.Key("a")
	if total(plays(app)) != 1 {
		t.Errorf("the keyboard played %v", plays(app))
	}
	k.keyboard = false
	app.Advance(time.Second)
	if !app.Exists("id:keys") {
		t.Error("no keys once the keyboard went")
	}
	// A keyboard the system does not report: its first key shows it.
	app.Key("s")
	if app.Exists("id:keys") {
		t.Error("the keys stayed after a key was pressed")
	}
	if total(plays(app)) != 2 {
		t.Errorf("the keyboard played %v", plays(app))
	}
}

func TestHoldingTheCornerStops(t *testing.T) {
	// Manual frames, so a step does not wait for the ring to fill.
	app := start(t, &fakeKiosk{}, nsgotest.Size(400, 800), nsgotest.ManualFrames())
	app.Press("id:start")
	finger := app.Touch("id:corner", core.Point{X: 45, Y: 45})
	app.Advance(time.Second)
	finger.Lift()
	if !app.Exists("id:corner") {
		t.Fatal("a short hold stopped the piano")
	}
	finger = app.Touch("id:corner", core.Point{X: 45, Y: 45})
	app.Advance(exitHold + 100*time.Millisecond)
	finger.Lift()
	if app.Exists("id:corner") || !app.Exists("id:start") {
		t.Error("holding the corner did not go back to the setup")
	}
	if app.StatusBar.Hidden {
		t.Error("the setup kept the system bars hidden")
	}
}

// TestScreens saves the screens as they show on a platform (go tool nsgo
// test -target macos -run TestScreens); headless it checks nothing more.
func TestScreens(t *testing.T) {
	k := &fakeKiosk{supported: true, volume: 0.7}
	app := nsgotest.Start(t, newRoot(k), nsgotest.Size(600, 620))
	app.WaitUntil(5*time.Second, func() bool { return !app.Exists("text:" + "Loading the piano…") })
	app.Screenshot("setup-computer")
	t.Logf("status: %q", app.Find("id:status").Text)
}

// TestFireworksKeepUpWithMashing plays more notes than the effects' pools
// hold, with and without reduced motion: every note still sounds as the
// oldest firework is reused.
func TestFireworksKeepUpWithMashing(t *testing.T) {
	for _, still := range []bool{false, true} {
		k := &fakeKiosk{supported: true}
		app := start(t, k, nsgotest.Environment(core.Environment{Audio: true, OS: core.OSMacOS, Idiom: core.IdiomDesktop, ReduceMotion: still}))
		app.GrantPermission(core.PermissionAccessibility)
		app.Advance(time.Second)
		app.Press("id:visuals")
		app.Press("id:start")
		for i := range 3 * burstSlots {
			k.onKey(kiosk.Key{Name: string(rune('a' + i%26))})
			app.Advance(100 * time.Millisecond)
		}
		if got := total(plays(app)); got != 3*burstSlots {
			t.Errorf("reduced motion %v: %d notes sounded, want %d", still, got, 3*burstSlots)
		}
	}
}

// TestLockedMouseHidesThePointer hides the pointer over the piano only
// while the mouse is locked: unlocked, parents need it for the corner.
func TestLockedMouseHidesThePointer(t *testing.T) {
	for _, locked := range []bool{false, true} {
		app := start(t, &fakeKiosk{supported: true}, onMac)
		app.GrantPermission(core.PermissionAccessibility)
		app.Advance(time.Second)
		if locked {
			app.Press("id:lockMouse")
		}
		app.Press("id:start")
		if hidden := app.Find("id:piano").Style.Cursor == core.CursorNone; hidden != locked {
			t.Errorf("mouse locked %v: pointer hidden %v", locked, hidden)
		}
	}
}

func TestSetupSaysWhetherAKeyboardIsAttached(t *testing.T) {
	k := &fakeKiosk{}
	app := start(t, k, nsgotest.Size(400, 800))
	label := func() string { return strings.Join(app.Texts(), " | ") }
	if l := label(); !strings.Contains(l, "No keyboard") {
		t.Errorf("without a keyboard the setup says %q", l)
	}
	k.keyboard = true
	app.Advance(time.Second)
	if l := label(); !strings.Contains(l, "Keyboard connected") {
		t.Errorf("with a keyboard the setup says %q", l)
	}
	app.Press("id:start")
	if !app.Exists("id:keyboardOn") {
		t.Error("the piano does not say it plays the keyboard")
	}
}

func TestTurningTheScreenAnimatesTheLayout(t *testing.T) {
	app := start(t, &fakeKiosk{}, nsgotest.Size(820, 1180))
	app.LayoutAnimation = nil
	app.Resize(1180, 820) // the setup page turns to landscape
	if app.LayoutAnimation == nil || app.LayoutAnimation.Update == nil {
		t.Fatal("turning the setup page did not animate")
	}
	app.Press("id:start")
	app.LayoutAnimation = nil
	app.Resize(1180, 900) // still landscape: no turn
	if app.LayoutAnimation != nil {
		t.Error("a resize that did not turn animated")
	}
	app.Resize(820, 1180) // the piano turns to portrait
	if app.LayoutAnimation == nil {
		t.Error("turning the piano did not animate")
	}
}

// TestPhonesLinkTheDesktopApp shows parents on a phone or tablet where to
// download the computer app; computers, which are that app, do not.
func TestPhonesLinkTheDesktopApp(t *testing.T) {
	app := start(t, &fakeKiosk{}, nsgotest.Size(400, 800))
	app.Press("id:desktop")
	if len(app.OpenedURLs) != 1 || app.OpenedURLs[0] != desktopURL {
		t.Errorf("the link opened %q, want %q", app.OpenedURLs, desktopURL)
	}
	mac := start(t, &fakeKiosk{supported: true, volume: 0.5}, onMac, nsgotest.Size(600, 800))
	if mac.Exists("id:desktop") {
		t.Error("the computer app links to itself")
	}
}

// TestVolumeSlidesBetweenTheEnds drags the volume's knob a little way and
// finds the piano a little louder: somewhere between the ends, not snapped
// to the quietest or the loudest.
func TestVolumeSlidesBetweenTheEnds(t *testing.T) {
	app := start(t, &fakeKiosk{supported: true}, onMac)
	tryVolume := func() float32 {
		app.Press("id:try")
		app.Advance(time.Second)
		s := app.Sounds[15] // C4, the chord's first note
		return s.Plays[len(s.Plays)-1].Volume
	}
	before := tryVolume() // at the default, 0.45
	app.Drag("id:volume-thumb", core.Point{X: 20})
	app.Settle()
	v := 0.45 * tryVolume() / before
	if v <= 0.46 || v >= 0.85 {
		t.Errorf("after a short drag the volume is %.2f, want a little above 0.45", v)
	}
}

// pitchesSince is the pitches each sound played since before, as
// plays(app) counted them, lowest sample first: each note's sample pitch
// moved by its rate.
func pitchesSince(app *nsgotest.App, before []int) []int {
	var pitches []int
	for i, s := range app.Sounds[:len(piano.Notes)] {
		for _, v := range s.Plays[before[i]:] {
			semitones := math.Round(12 * math.Log2(float64(v.Rate)))
			pitches = append(pitches, piano.Pentatonic.Pitch(i)+int(semitones))
		}
	}
	return pitches
}

// playing starts the piano on a Mac with the setup's switches named on.
func playing(t *testing.T, on ...string) (*nsgotest.App, *fakeKiosk) {
	k := &fakeKiosk{supported: true}
	app := start(t, k, onMac)
	app.GrantPermission(core.PermissionAccessibility)
	app.Advance(time.Second)
	for _, id := range on {
		app.Press("id:" + id)
	}
	app.Press("id:start")
	return app, k
}

func TestAPalmPlaysOneSoftChord(t *testing.T) {
	app, k := playing(t)
	before := plays(app)
	// The a key plays E3; a hand landing with it adds E minor over it.
	for _, name := range []string{"a", "s", "d", "f", "g"} {
		k.onKey(kiosk.Key{Name: name})
		app.Advance(5 * time.Millisecond)
	}
	// Still resting and rolling on the keys, the hand plays nothing more.
	for _, name := range []string{"h", "j"} {
		app.Advance(100 * time.Millisecond)
		k.onKey(kiosk.Key{Name: name})
	}
	app.Advance(time.Second)
	root := piano.Pentatonic.Pitch(piano.NoteForKey("a"))
	got := pitchesSince(app, before)
	slices.Sort(got)
	want := append([]int{root}, piano.Chord(root)...)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("a palm played %v, want %v", got, want)
	}
	// Two keys together are two notes.
	before = plays(app)
	k.onKey(kiosk.Key{Name: "z"})
	k.onKey(kiosk.Key{Name: "m"})
	app.Advance(time.Second)
	if n := total(plays(app)) - total(before); n != 2 {
		t.Errorf("two keys together played %d notes, want 2", n)
	}
}

func TestMagicMelodyPlaysASong(t *testing.T) {
	app, k := playing(t, "magic")
	var heard []int
	for i := range 14 {
		before := plays(app)
		k.onKey(kiosk.Key{Name: string(rune('a' + i*7%26))})
		app.Advance(300 * time.Millisecond)
		heard = append(heard, pitchesSince(app, before)...)
	}
	if want := piano.Songs[0][:14]; !slices.Equal(heard, want) {
		t.Errorf("mashing played %v, want Twinkle, Twinkle %v", heard, want)
	}
	// After a long pause the song starts over.
	app.Advance(piano.MelodyPause + time.Second)
	before := plays(app)
	k.onKey(kiosk.Key{Name: "q"})
	app.Advance(time.Second)
	if got := pitchesSince(app, before); !slices.Equal(got, piano.Songs[0][:1]) {
		t.Errorf("after a pause the song went on with %v", got)
	}
}

func TestBigKeysPlayTheirToys(t *testing.T) {
	app, k := playing(t)
	toy := func(tt sound.Toy) int { return len(piano.Notes) + int(tt) }
	k.onKey(kiosk.Key{Name: "space"})
	app.Advance(time.Second)
	k.onKey(kiosk.Key{Name: "enter"})
	app.Advance(time.Second)
	k.onKey(kiosk.Key{Name: "kpenter"})
	app.Advance(time.Second)
	n := plays(app)
	if n[toy(sound.Drum)] != 1 || n[toy(sound.Bell)] != 2 || total(n) != 3 {
		t.Errorf("space, return and enter played %v", n)
	}
}
