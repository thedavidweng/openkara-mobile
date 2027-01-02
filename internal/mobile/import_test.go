package mobile

import (
	"errors"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/thedavidweng/openkara/internal/model"
	"github.com/thedavidweng/openkara/internal/ui/state"
	"github.com/thedavidweng/openkara/mobile/internal/importer"
)

func TestImportButtonAndChoiceSheet(t *testing.T) {
	store := newStore(t)
	store.LibraryStatus.Set(state.LibraryStatus{Ready: true})
	tester := ui.NewTester(newApp(store, false, &fakeHost{}).libraryPage, 390, 844)
	defer tester.Close()
	if _, ok := tester.Find("Import"); !ok {
		t.Fatalf("no import button: %q", tester.Texts())
	}
	click(t, tester, "Import")
	if !tester.HasExactText("Audio files") || !tester.HasExactText("Library from your computer") {
		t.Fatalf("choice sheet shows %q", tester.Texts())
	}
	audio, ok := tester.Find("Audio files")
	if !ok || audio.H > 180 || audio.Y < 400 {
		t.Fatalf("audio option frame %+v", audio)
	}
	library, ok := tester.Find("Library from your computer")
	if !ok || library.H > 180 || library.Y+library.H > 844 {
		t.Fatalf("library option frame %+v", library)
	}
	click(t, tester, "Close")
	if tester.HasExactText("Audio files") {
		t.Fatal("choice sheet stays open")
	}
}

func TestUnsupportedOpusDoesNotPlay(t *testing.T) {
	store, h := newStore(t), &fakeHost{}
	title, ext := "Blocked", "opus"
	store.Songs.Set([]model.Song{{Hash: "opus", Title: &title, OriginalExt: &ext}})
	store.LibraryStatus.Set(state.LibraryStatus{Ready: true})
	tester := ui.NewTester(newApp(store, false, h).libraryPage, 390, 844)
	defer tester.Close()
	click(t, tester, "Blocked, Unknown Artist, Original")
	tester.Advance(time.Second)
	if len(h.asked) != 0 {
		t.Errorf("opened %q", h.asked)
	}
	if store.Playback.Peek().SongID != nil {
		t.Fatal("played an Opus song")
	}
}

func TestInterruptedImportCard(t *testing.T) {
	store := newStore(t)
	store.Songs.Set(songs(1))
	a := newApp(store, false, &fakeHost{})
	a.imp.showInterrupted()
	tester := ui.NewTester(a.libraryPage, 390, 844)
	defer tester.Close()
	if !tester.HasExactText("Import didn't finish") || !tester.HasExactText("OpenKara closed before the import finished. Your other songs aren't affected. Start the import again.") {
		t.Fatalf("interrupted card shows %q", tester.Texts())
	}
	if tester.HasExactText("Retry") {
		t.Fatal("interrupted card offers retry")
	}
}

func TestImportCardFollowsFolderProgress(t *testing.T) {
	store := newStore(t)
	store.Songs.Set(songs(1))
	song := store.Songs.Get()[0]
	duration := uint64(1000)
	store.Playback.Set(model.PlaybackSnapshot{SongID: &song.Hash, State: model.PlaybackPlaying, IsPlaying: true, DurationMS: &duration, TempoRate: 1})
	store.CurrentSong.Set(&song)
	a := newApp(store, false, &fakeHost{})
	tester := ui.NewTester(a.libraryPage, 390, 844)
	defer tester.Close()
	a.imp.busy.Set(true)
	a.imp.card.Set(cardState{kind: cardPreparing, title: "Checking files…"})
	tester.Advance(time.Millisecond)
	if !tester.HasExactText("Checking files…") {
		t.Fatalf("preparing card shows %q", tester.Texts())
	}
	a.imp.progressFolder(50, 100)
	tester.Advance(time.Millisecond)
	if tester.HasExactText("Checking files…") || !tester.HasExactText("Importing") {
		t.Fatalf("progress card stayed on checking: %q", tester.Texts())
	}
	a.imp.busy.Set(false)
	a.imp.card.Set(cardState{kind: cardWaitSwitch, title: "Imported Night Set", second: "1 song", switchID: "lib", canClose: true})
	tester.Advance(time.Millisecond)
	if !tester.HasExactText("Imported Night Set") {
		t.Fatalf("wait card shows %q", tester.Texts())
	}
}

func TestLibrarySwitchWaitsUntilImportUnlocks(t *testing.T) {
	var session importer.Session
	started := make(chan struct{})
	release := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		done <- session.Run(t.TempDir(), false, func() error {
			close(started)
			<-release
			return nil
		})
	}()
	<-started
	if err := session.Run(t.TempDir(), false, func() error { return nil }); !errors.Is(err, importer.ErrBusy) {
		t.Fatalf("switch during import: %v", err)
	}
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if err := session.Run(t.TempDir(), false, func() error { return nil }); err != nil {
		t.Fatalf("switch after import: %v", err)
	}
}

func TestImportProgressDoesNotLeaveTheWindow(t *testing.T) {
	store := newStore(t)
	a := newApp(store, false, &fakeHost{})
	a.imp.busy.Set(true)
	a.imp.progressFolder(40, 100)
	a.imp.progressSongs(importer.SongsProgress{Done: 2, Total: 4})
	if a.imp.card.Peek().kind != cardSongs && a.imp.card.Peek().kind != cardFolder {
		t.Fatalf("progress card is %v", a.imp.card.Peek().kind)
	}
}

func TestPlaybackBlockOnlyConfirmedFormats(t *testing.T) {
	opus, wma, mp3 := "opus", "WMA", "mp3"
	if playbackBlock(&model.Song{OriginalExt: &opus}) != "Opus" {
		t.Fatal("opus")
	}
	if playbackBlock(&model.Song{OriginalExt: &wma}) != "WMA" {
		t.Fatal("wma")
	}
	if playbackBlock(&model.Song{OriginalExt: &mp3}) != "" {
		t.Fatal("mp3")
	}
	if playbackBlock(&model.Song{}) != "" {
		t.Fatal("unknown")
	}
}

func TestImportChoiceDrag(t *testing.T) {
	store := newStore(t)
	store.LibraryStatus.Set(state.LibraryStatus{Ready: true})
	tester := ui.NewTester(newApp(store, false, &fakeHost{}).libraryPage, 390, 844)
	defer tester.Close()
	click(t, tester, "Import")
	tester.Advance(time.Second)
	closeButton, ok := tester.Find("Close")
	if !ok {
		t.Fatal("no Close button")
	}
	start := ui.Point{X: 195, Y: closeButton.Y - sheetGrabberHotZone + 2}
	for _, dy := range []float32{30, 160} {
		end := ui.Point{X: start.X, Y: start.Y + dy}
		tester.FingerDown(start)
		tester.FingerMove(end)
		moved, ok := tester.Find("Close")
		if !ok || moved.Y-closeButton.Y != dy {
			t.Fatalf("pulled %v pt, Close moved %v pt", dy, moved.Y-closeButton.Y)
		}
		tester.Advance(250 * time.Millisecond)
		tester.FingerUp(end)
		tester.Advance(time.Second)
		if tester.HasExactText("Audio files") != (dy == 30) {
			t.Fatalf("unexpected sheet state after %v pt drag from %+v, Close: %+v", dy, start, closeButton)
		}
	}
}
