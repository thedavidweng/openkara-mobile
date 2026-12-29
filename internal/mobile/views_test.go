package mobile

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	core "github.com/thedavidweng/openkara/internal/app"
	"github.com/thedavidweng/openkara/internal/i18n"
	"github.com/thedavidweng/openkara/internal/model"
	"github.com/thedavidweng/openkara/internal/ui/state"
)

func newStore(t *testing.T) *state.Store {
	t.Helper()
	dir := t.TempDir()
	runtime, err := core.NewRuntime(context.Background(), core.RuntimeOptions{AppDataDir: dir, LibraryRoot: dir + "/library"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = runtime.Close() })
	// Background results are dropped: the tests set the state themselves.
	return state.NewStore(runtime.Services, func(func()) {})
}

func songs(n int) []model.Song {
	list := make([]model.Song, n)
	for i := range list {
		title, artist := fmt.Sprintf("Song %d", i), "Singer"
		list[i] = model.Song{Hash: fmt.Sprintf("hash-%d", i), Title: &title, Artist: &artist}
	}
	return list
}

func TestLibraryViewListsSongsAndOpensTheOneTapped(t *testing.T) {
	store := newStore(t)
	var opened string
	tester := ui.NewTester(LibraryView(store, func(title string) { opened = title }), 390, 844)
	defer tester.Close()
	if !tester.HasExactText("No songs yet.") {
		t.Fatalf("empty library shows %q", tester.Texts())
	}
	store.Songs.Set(songs(5000))
	tester.Advance(100 * time.Millisecond)
	if !tester.HasExactText("Song 0") || tester.HasExactText("No songs yet.") {
		t.Fatalf("library shows %q", tester.Texts())
	}
	if made := len(tester.Texts()); made > 100 {
		t.Errorf("a list of 5000 songs made %d texts, so it builds rows off screen", made)
	}
	if err := tester.Click("Song 2"); err != nil {
		t.Fatal(err)
	}
	if opened != "Song 2" {
		t.Errorf("opened %q", opened)
	}
}

func TestSingViewShowsLyricsAndControls(t *testing.T) {
	store := state.NewMirrorStore() // It shows the state it is given and loads nothing.
	store.Services = &core.Services{I18n: i18n.Must("en")}
	song, duration := "hash-0", uint64(90000)
	store.Playback.Set(model.PlaybackSnapshot{SongID: &song, State: model.PlaybackPlaying, IsPlaying: true, DurationMS: &duration, TempoRate: 1})
	store.Lyrics.Set(&model.LyricsDocument{SongID: song, Timing: model.LyricsTimingLine, Lines: []model.LyricLine{{Text: "A line of lyrics"}}})
	tester := ui.NewTester(SingView(store), 390, 844)
	defer tester.Close()
	tester.Advance(time.Second)
	if !tester.HasExactText("A line of lyrics") {
		t.Errorf("no lyrics in %q", tester.Texts())
	}
	if _, ok := tester.Find("Pause"); !ok {
		t.Error("no playback controls")
	}
}
