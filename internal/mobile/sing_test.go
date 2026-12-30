package mobile

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/thedavidweng/openkara/internal/audio"
	"github.com/thedavidweng/openkara/internal/model"
	"github.com/thedavidweng/openkara/internal/ui/state"
)

// withStems gives the song that plays stems, whose levels are all 80%.
func withStems(store *state.Store, mode model.StemMode) {
	now := store.Playback.Peek()
	now.HasStems, now.StemMode = mode != "", &mode
	now.StemVolumes = model.StemLevels{Vocals: 0.8, Accompaniment: 0.8, Drums: 0.8, Bass: 0.8, Other: 0.8, Master: 1}
	store.ApplyPlaybackSnapshot(now)
}

func singPageFor(t *testing.T, mode model.StemMode) (*state.Store, *fakeHost, *ui.Tester) {
	t.Helper()
	store, h := newStore(t), &fakeHost{}
	list := songs(2)
	store.Songs.Set(list)
	sing(store, &list[0])
	withStems(store, mode)
	tester := ui.NewTester(newApp(store, false, h).singPage, 390, 844)
	t.Cleanup(tester.Close)
	tester.Advance(time.Second)
	return store, h, tester
}

func TestSingPage(t *testing.T) {
	store, h, tester := singPageFor(t, "")
	for _, text := range []string{"Song 0", "Singer", "First line", "1:30"} {
		if !tester.HasExactText(text) {
			t.Errorf("%q is missing from %q", text, tester.Texts())
		}
	}
	for name, size := range map[string]float32{"Close": 44, "Sound": 52, "Start over": 52, "Pause": 76, "Next": 52} {
		if button, ok := tester.AccessByRole(ui.RoleButton, name); !ok || button.Bounds.W != size || button.Bounds.H != size {
			t.Errorf("%s is %+v", name, button)
		}
	}
	bar, _ := tester.AccessByRole(ui.RoleSlider, "Seek bar")
	if bar.Bounds.X != singSide || bar.Bounds.W != 390-2*singSide {
		t.Errorf("the seek bar is at %v", bar.Bounds)
	}
	click(t, tester, "Close")
	if !slices.Equal(h.asked, []string{"close"}) {
		t.Errorf("asked for %q", h.asked)
	}
	store.Playback.Set(model.PlaybackSnapshot{})
	tester.Advance(time.Second)
	if _, ok := tester.AccessByRole(ui.RoleButton, "Next"); ok || !tester.HasExactText("Nothing is playing") {
		t.Errorf("no song shows %q", tester.Texts())
	}
}

func TestSoundPanelShowsTheStemsOfTheSong(t *testing.T) {
	for mode, want := range map[model.StemMode][]string{
		"":                 nil,
		model.StemModeTwo:  {"Vocals", "Accompaniment"},
		model.StemModeFour: {"Vocals", "Drums", "Bass", "Other"},
	} {
		_, _, tester := singPageFor(t, mode)
		click(t, tester, "Sound")
		for _, name := range []string{"Vocals", "Accompaniment", "Drums", "Bass", "Other"} {
			slider, ok := tester.AccessByRole(ui.RoleSlider, name)
			if ok != slices.Contains(want, name) || ok && slider.Value != "80%" {
				t.Errorf("in mode %q %s shows: %v, %q", mode, name, ok, slider.Value)
			}
		}
		if !tester.HasExactText("Key") || !tester.HasExactText("1.00×") {
			t.Errorf("in mode %q the panel shows %q", mode, tester.Texts())
		}
		click(t, tester, "Done")
		if tester.HasExactText("Key") {
			t.Error("the panel stays open")
		}
	}
}

func TestSingPageNamesTheSongOnItsWay(t *testing.T) {
	store := newStore(t)
	list := songs(1)
	a := newApp(store, false, &fakeHost{})
	tester := ui.NewTester(a.singPage, 390, 844)
	defer tester.Close()
	a.opening.Set(&list[0])
	tester.Advance(time.Second)
	if !tester.HasExactText("Song 0") || tester.HasExactText("Nothing is playing") {
		t.Errorf("while it loads the page shows %q", tester.Texts())
	}
	a.opening.Set(nil)
	tester.Advance(time.Second)
	if tester.HasExactText("Song 0") || !tester.HasExactText("Nothing is playing") {
		t.Errorf("after it failed the page shows %q", tester.Texts())
	}
}

func TestLyricsMakeRoomForTheSoundPanel(t *testing.T) {
	_, _, tester := singPageFor(t, model.StemModeFour)
	next, _ := tester.AccessByRole(ui.RoleButton, "Next")
	click(t, tester, "Sound")
	title, ok := tester.AccessByRole(ui.RoleHeading, "Sound")
	line, found := tester.Find("First line")
	if !ok || title.Bounds.Y >= next.Bounds.Y {
		t.Errorf("the panel's title is at %v, the controls were at %v", title.Bounds, next.Bounds)
	}
	if !found || line.Y+line.H > title.Bounds.Y {
		t.Errorf("the line is at %v, under the panel at %v", line, title.Bounds)
	}
}

func TestSingPageShowsErrors(t *testing.T) {
	store, _, tester := singPageFor(t, model.StemModeFour)
	store.Toasts.Set([]state.ToastNotification{{ID: "1", Kind: state.ToastError, Title: "It broke"}})
	tester.Advance(time.Second)
	shownAbove := func(what string, top float32) {
		t.Helper()
		toast, ok := tester.AccessByRole(ui.RoleAlert, "It broke")
		if b := toast.Bounds; !ok || b.X != 12 || b.W != 390-24 || b.Y+b.H > top {
			t.Errorf("the error is at %v, want it above %s at %v", b, what, top)
		}
	}
	bar, _ := tester.AccessByRole(ui.RoleSlider, "Seek bar")
	shownAbove("the controls", bar.Bounds.Y)
	click(t, tester, "Sound")
	if _, ok := tester.Find("It broke"); !ok {
		t.Error("the error goes away as the sound panel opens")
	}
	click(t, tester, "Done")
	store.Playback.Set(model.PlaybackSnapshot{})
	tester.Advance(time.Second)
	shownAbove("the end of the page", 844)
}

func TestMuteBringsTheLevelBack(t *testing.T) {
	store, _, tester := singPageFor(t, model.StemModeTwo)
	click(t, tester, "Sound")
	click(t, tester, "Mute Vocals")
	if got := store.StemLevels.Peek(); got.Vocals != 0 || got.Accompaniment != 0.8 {
		t.Errorf("muted the levels are %+v", got)
	}
	if !tester.HasExactText("Muted") && !tester.HasExactText("0%") {
		t.Errorf("muted the panel shows %q", tester.Texts())
	}
	click(t, tester, "Unmute Vocals")
	if got := store.StemLevels.Peek().Vocals; got != 0.8 {
		t.Errorf("the vocals come back at %v", got)
	}
}

func TestStemSliderLeavesTheNextSongAlone(t *testing.T) {
	store, _, tester := singPageFor(t, model.StemModeTwo)
	click(t, tester, "Sound")
	slider, _ := tester.AccessByRole(ui.RoleSlider, "Vocals")
	at := func(part float32) ui.Point {
		return ui.Point{X: slider.Bounds.X + slider.Bounds.W*part, Y: slider.Bounds.Y + slider.Bounds.H/2}
	}
	tester.FingerDown(at(0.8))
	tester.FingerMove(at(0.6))
	tester.FingerMove(at(0.5))
	tester.Advance(time.Second)
	if got := store.StemLevels.Peek().Vocals; got < 0.45 || got > 0.55 {
		t.Errorf("held the vocals are at %v", got)
	}
	next, song := store.Playback.Peek(), "hash-1"
	next.SongID = &song
	store.ApplyPlaybackSnapshot(next)
	tester.Advance(time.Second)
	tester.FingerMove(at(0.2))
	tester.FingerUp(at(0.2))
	tester.Advance(time.Second)
	if got := store.StemLevels.Peek().Vocals; got != 0.8 {
		t.Errorf("the next song's vocals are at %v", got)
	}
	if now, _ := tester.AccessByRole(ui.RoleSlider, "Vocals"); now.Value != "80%" {
		t.Errorf("in the next song the slider is at %q", now.Value)
	}
}

func TestKeyAndTempoStopAtTheirEnds(t *testing.T) {
	store := newStore(t)
	list := songs(1)
	store.Songs.Set(list)
	sing(store, &list[0])
	store.TempoRatio.Set(1)
	a := newApp(store, false, &fakeHost{})
	tester := ui.NewTester(a.singPage, 390, 844)
	defer tester.Close()
	tester.Advance(time.Second)
	click(t, tester, "Sound")
	for range 20 {
		a.changeKey(-1)
		a.changeTempo(audio.TempoStep)
	}
	tester.Advance(time.Second)
	if !tester.HasExactText("\u22126") || !tester.HasExactText("1.50×") {
		t.Errorf("at the ends the panel shows %q", tester.Texts())
	}
	for key, want := range map[string]bool{"player.lowerKey": true, "player.raiseKey": false, "player.decreaseTempo": false, "player.increaseTempo": true} {
		if button, ok := tester.AccessByRole(ui.RoleButton, a.text(key)); !ok || button.Disabled != want {
			t.Errorf("%s is %+v", key, button)
		}
	}
}

func TestTabletSoundPopover(t *testing.T) {
	store := newStore(t)
	list := songs(1)
	store.Songs.Set(list)
	sing(store, &list[0])
	withStems(store, model.StemModeTwo)
	tester := ui.NewTester(newApp(store, true, &fakeHost{}).tabletView, 1133, 744)
	defer tester.Close()
	tester.Advance(time.Second)
	for _, open := range []bool{true, false} {
		// The open panel is called Sound too.
		button, _ := tester.AccessByRole(ui.RoleButton, "Sound")
		tester.ClickAt(button.Bounds.Center())
		tester.Advance(time.Second)
		if button, ok := tester.AccessByRole(ui.RoleButton, "Sound"); !ok || button.Expanded != open {
			t.Errorf("the button is %+v", button)
		}
		if _, ok := tester.AccessByRole(ui.RoleSlider, "Vocals"); ok != open {
			t.Errorf("the panel shows: %v, want %v", ok, open)
		}
	}
}

func TestTabletLyricsPopover(t *testing.T) {
	store := newStore(t)
	list := songs(1)
	store.Songs.Set(list)
	sing(store, &list[0])
	tester := ui.NewTester(newApp(store, true, &fakeHost{}).tabletView, 1133, 744)
	defer tester.Close()
	tester.Advance(time.Second)
	if _, ok := tester.AccessByRole(ui.RoleButton, "Increase lyrics size"); ok {
		t.Fatal("floating controls are still exposed")
	}
	lyrics, ok := tester.AccessByRole(ui.RoleButton, "Lyrics controls")
	sound, soundOK := tester.AccessByRole(ui.RoleButton, "Sound")
	if !ok || !soundOK || lyrics.Bounds.X+lyrics.Bounds.W > sound.Bounds.X+1 {
		t.Fatalf("lyrics button should sit left of sound: %+v sound %+v", lyrics, sound)
	}
	tester.ClickAt(lyrics.Bounds.Center())
	tester.Advance(time.Second)
	heading, ok := tester.AccessByRole(ui.RoleHeading, "Lyrics")
	if !ok || heading.Bounds.Y < lyrics.Bounds.Y+lyrics.Bounds.H {
		t.Fatalf("panel should open below the button: heading %+v button %+v", heading, lyrics)
	}
	if !tester.HasExactText("Size") {
		t.Fatalf("size controls missing from %q", tester.Texts())
	}
	store.Lyrics.Set(nil)
	tester.Advance(time.Second)
	if _, ok := tester.AccessByRole(ui.RoleButton, "Lyrics controls"); ok {
		t.Error("lyrics controls remain without lyrics")
	}
}

func TestScreenStaysOnWhilePlaying(t *testing.T) {
	store, front := newStore(t), ui.NewSignal(true)
	taken, released := 0, 0
	stayAwake(store, front, func() func() {
		taken++
		return func() { released++ }
	})
	play := func(playing bool, position uint64) {
		store.Playback.Set(model.PlaybackSnapshot{IsPlaying: playing, PositionMS: position})
	}
	for i, step := range []struct {
		do              func()
		taken, released int
	}{
		{func() {}, 0, 0},
		{func() { play(true, 0) }, 1, 0},
		{func() { play(true, 1000) }, 1, 0},
		{func() { front.Set(false) }, 1, 1},
		{func() { front.Set(true) }, 2, 1},
		{func() { play(false, 1000) }, 2, 2},
		{func() { front.Set(false) }, 2, 2},
	} {
		step.do()
		if taken != step.taken || released != step.released {
			t.Errorf("after step %d taken %d and released %d times, want %d and %d", i, taken, released, step.taken, step.released)
		}
	}
}
