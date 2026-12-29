package mobile

import (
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
