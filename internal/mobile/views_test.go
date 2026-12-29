package mobile

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	core "github.com/thedavidweng/openkara/internal/app"
	"github.com/thedavidweng/openkara/internal/config"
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
	store := state.NewStore(runtime.Services, func(func()) {})
	store.LibraryStatus.Set(state.LibraryStatus{Ready: true})
	return store
}

func songs(n int) []model.Song {
	list := make([]model.Song, n)
	for i := range list {
		title, artist := fmt.Sprintf("Song %d", i), "Singer"
		list[i] = model.Song{Hash: fmt.Sprintf("hash-%d", i), Title: &title, Artist: &artist}
	}
	return list
}

// separated has two stems for song 1 and four for song 2.
func separated() map[string]model.SeparationStatus {
	file := "stem"
	return map[string]model.SeparationStatus{
		"hash-0": {State: model.SeparationState("running")},
		"hash-1": {State: model.SeparationCompleted, StemPaths: model.StemPaths{Vocals: &file, Accomp: &file}},
		"hash-2": {State: model.SeparationCompleted, StemPaths: model.StemPaths{Vocals: &file, Drums: &file, Bass: &file, Other: &file}},
	}
}

func sing(store *state.Store, song *model.Song) {
	duration := uint64(90000)
	store.Playback.Set(model.PlaybackSnapshot{SongID: &song.Hash, State: model.PlaybackPlaying, IsPlaying: true, DurationMS: &duration, TempoRate: 1})
	store.CurrentSong.Set(song)
	store.Lyrics.Set(&model.LyricsDocument{SongID: song.Hash, Timing: model.LyricsTimingLine, Lines: []model.LyricLine{
		{TimeMS: 1000, Text: "First line"}, {TimeMS: 5000, Text: " "}, {TimeMS: 9000, Text: "Second line"},
	}})
}

// fakeHost notes what the screens ask for.
type fakeHost struct{ asked []string }

func (h *fakeHost) note(s string)                          { h.asked = append(h.asked, s) }
func (h *fakeHost) openLyrics()                            { h.note("lyrics") }
func (h *fakeHost) closeLyrics()                           { h.note("close") }
func (h *fakeHost) openSettings()                          { h.note("settings") }
func (h *fakeHost) openPlaylist(playlist model.Playlist)   { h.note("playlist " + playlist.Name) }
func (h *fakeHost) setAppearance(p config.ThemePreference) { h.note("appearance " + string(p)) }
func (h *fakeHost) setLanguage(code string)                { h.note("language " + code) }
func (h *fakeHost) version() string                        { return "1.2.3" }
func (h *fakeHost) screen() (width, height float32)        { return 1133, 744 }

func click(t *testing.T, tester *ui.Tester, name string) {
	t.Helper()
	if err := tester.Click(name); err != nil {
		t.Fatal(err)
	}
	tester.Advance(time.Second)
}

func titles(tester *ui.Tester) []string {
	var found []string
	for _, text := range tester.Texts() {
		if strings.HasPrefix(text, "Song ") && !strings.Contains(text, ",") {
			found = append(found, text)
		}
	}
	return slices.Compact(found)
}

func TestLibraryListsSongsAndOpensTheOneTapped(t *testing.T) {
	store, h := newStore(t), &fakeHost{}
	tester := ui.NewTester(newApp(store, false, h).libraryPage, 390, 844)
	defer tester.Close()
	if !tester.HasExactText("No songs in the library") || tester.HasExactText("Adjustable vocals") {
		t.Fatalf("empty library shows %q", tester.Texts())
	}
	store.Songs.Set(songs(5000))
	tester.Advance(100 * time.Millisecond)
	if !tester.HasExactText("Song 0") || tester.HasExactText("No songs in the library") {
		t.Fatalf("library shows %q", tester.Texts())
	}
	if made := len(tester.Texts()); made > 150 {
		t.Errorf("a list of 5000 songs made %d texts, so it builds rows off screen", made)
	}
	click(t, tester, "Song 2")
	click(t, tester, "Settings")
	if want := []string{"lyrics", "settings"}; !slices.Equal(h.asked, want) {
		t.Errorf("asked for %q, want %q", h.asked, want)
	}
}

func TestSearchAndFilters(t *testing.T) {
	store, h := newStore(t), &fakeHost{}
	list := songs(4)
	artist := "Ärzte"
	list[3].Artist = &artist
	store.Songs.Set(list)
	store.SeparationProgress.Set(separated())
	store.Playlists.Set([]model.Playlist{{ID: "p", Name: "Friday"}})
	a := newApp(store, false, h)
	tester := ui.NewTester(a.libraryPage, 390, 844)
	defer tester.Close()

	click(t, tester, "Adjustable vocals")
	if got := titles(tester); !slices.Equal(got, []string{"Song 1", "Song 2"}) {
		t.Errorf("songs with stems are %q", got)
	}
	click(t, tester, "Playlists")
	click(t, tester, "Friday")
	if !slices.Equal(h.asked, []string{"playlist Friday"}) {
		t.Errorf("asked for %q", h.asked)
	}
	click(t, tester, "All")
	if err := tester.Focus("Search library"); err != nil {
		t.Fatal(err)
	}
	for _, letter := range "ärz" {
		tester.Type(string(letter)) // The field must keep the focus as the list changes.
		tester.Advance(time.Second)
	}
	if got := titles(tester); !slices.Equal(got, []string{"Song 3"}) {
		t.Errorf("search found %q", got)
	}
	tester.Type("x")
	tester.Advance(time.Second)
	if !tester.HasExactText("No songs found") {
		t.Errorf("search without results shows %q", tester.Texts())
	}
	click(t, tester, "Clear search")
	if got := titles(tester); len(got) != 4 {
		t.Errorf("cleared search shows %q", got)
	}
}

func TestPlaylistKeepsItsOrder(t *testing.T) {
	store := newStore(t)
	store.Songs.Set(songs(5))
	list := newSongList()
	list.showPlaylist(store, "p")
	if got := list.status(store); got != listLoading {
		t.Errorf("status is %v before the songs are read", got)
	}
	list.tracks.Set([]string{"hash-3", "gone", "hash-1"})
	var got []string
	for _, r := range list.rows(store) {
		if r.kind == songRow {
			got = append(got, r.song.Hash)
		}
	}
	if !slices.Equal(got, []string{"hash-3", "hash-1"}) {
		t.Errorf("playlist has %q", got)
	}
}

func TestSearchedPlaylistOpensWithAllItsSongs(t *testing.T) {
	store := newStore(t)
	store.Songs.Set(songs(4))
	store.Playlists.Set([]model.Playlist{{ID: "p", Name: "Friday"}})
	a := newApp(store, true, &fakeHost{})
	tester := ui.NewTester(a.tabletView, 800, 900)
	defer tester.Close()
	click(t, tester, "Playlists")
	if err := tester.Focus("Search library"); err != nil {
		t.Fatal(err)
	}
	tester.Type("fri")
	tester.Advance(time.Second)
	click(t, tester, "Friday")
	a.library.tracks.Set([]string{"hash-3"})
	tester.Advance(time.Second)
	if got := titles(tester); !slices.Equal(got, []string{"Song 3"}) {
		t.Errorf("the playlist lists %q, shows %q", got, tester.Texts())
	}
}

func TestPlaylistThatFailsToLoadCanBeRetried(t *testing.T) {
	services := newStore(t).Services
	posted := make(chan func(), 16)
	store := state.NewStore(services, func(fn func()) { posted <- fn })
	store.LibraryStatus.Set(state.LibraryStatus{Ready: true})
	store.Songs.Set(songs(4))
	store.Playlists.Set([]model.Playlist{{ID: "p", Name: "Friday"}})
	db, _, err := services.Library.ActiveLibraryDatabase()
	if err != nil {
		t.Fatal(err)
	}
	run := func(query string) {
		t.Helper()
		if _, err := db.ExecContext(t.Context(), query); err != nil {
			t.Fatal(err)
		}
	}
	a := newApp(store, true, &fakeHost{})
	tester := ui.NewTester(a.tabletView, 1133, 744)
	defer tester.Close()
	// await runs what was posted until the text shows.
	await := func(text string) {
		t.Helper()
		timeout := time.After(5 * time.Second)
		for !tester.HasExactText(text) {
			select {
			case fn := <-posted:
				fn()
				tester.Advance(time.Second)
			case <-timeout:
				t.Fatalf("%q is missing from %q", text, tester.Texts())
			}
		}
	}

	run("ALTER TABLE playlist_songs RENAME TO broken")
	click(t, tester, "Friday")
	await("Retry")
	next := func() {
		t.Helper()
		select {
		case fn := <-posted:
			fn()
		case <-time.After(5 * time.Second):
			t.Fatal("nothing more is posted")
		}
	}
	for len(store.Toasts.Peek()) == 0 {
		next()
	}
	if toast := store.Toasts.Peek()[0]; toast.Title != "Couldn't load this list." || toast.Message != "" {
		t.Errorf("the toast says %q, %q", toast.Title, toast.Message)
	}
	click(t, tester, "Retry")
	if tester.HasExactText("Retry") {
		t.Error("the error stays while the list is read again")
	}
	await("Retry")
	run("ALTER TABLE broken RENAME TO playlist_songs")
	click(t, tester, "Retry")
	await("No songs found")
	if left := store.Toasts.Peek(); len(left) != 0 {
		t.Errorf("read, the list still has the toasts %v", left)
	}
}

func TestSongRowsSayTheirStems(t *testing.T) {
	store := newStore(t)
	list := songs(3)
	store.Songs.Set(list)
	store.SeparationProgress.Set(separated())
	sing(store, &list[2])
	tester := ui.NewTester(newApp(store, false, &fakeHost{}).libraryPage, 390, 844)
	defer tester.Close()
	tester.Advance(time.Second)
	for _, name := range []string{
		"Song 0, Singer, Original", "Song 1, Singer, 2 stems", "Song 2, Singer, 4 stems, Now playing",
		"Add Song 1 to queue", "Now playing, Song 2, Singer",
	} {
		button, ok := tester.AccessByRole(ui.RoleButton, name)
		if !ok {
			t.Errorf("no button %q", name)
			continue
		}
		if button.Bounds.W < touch || button.Bounds.H < touch {
			t.Errorf("%q is %v", name, button.Bounds)
		}
	}
	for i, want := range []int{0, 2, 4} {
		if got := len(stemsOf(separated()[list[i].Hash])); got != want {
			t.Errorf("song %d has %d bars, want %d", i, got, want)
		}
	}
}

func TestSecondLineOfTheSongPlaying(t *testing.T) {
	store := newStore(t)
	list := songs(2)
	sing(store, &list[0])
	a := newApp(store, false, &fakeHost{})
	for at, want := range map[uint64]string{0: "Singer", 1000: "First line", 6000: "First line", 9500: "Second line"} {
		store.PlaybackPositionMS.Set(at)
		if got := a.secondLine(&list[0]); got != want {
			t.Errorf("at %d ms it says %q, want %q", at, got, want)
		}
	}
	if got := a.secondLine(&list[1]); got != "Singer" {
		t.Errorf("another song says %q", got)
	}
	store.Lyrics.Set(&model.LyricsDocument{SongID: "hash-0", Timing: model.LyricsTimingPlain, Lines: []model.LyricLine{{Text: "Words"}}})
	if got := a.secondLine(&list[0]); got != "Singer" {
		t.Errorf("lyrics without times say %q", got)
	}
}

func TestSongPlayingShowsOverTheTabsOnly(t *testing.T) {
	store := newStore(t)
	list := songs(2)
	tester := ui.NewTester(newApp(store, false, &fakeHost{}).comingPage(onlineSection), 390, 844)
	defer tester.Close()
	if _, ok := tester.Find("Next"); ok {
		t.Error("a bar without a song")
	}
	sing(store, &list[0])
	tester.Advance(time.Second)
	if _, ok := tester.Find("Next"); !ok {
		t.Error("no bar for the song playing")
	}
	tester.SetInsets(0, 0, 336, 0)
	tester.Advance(time.Second)
	if _, ok := tester.Find("Next"); ok {
		t.Error("the bar shows over the keyboard")
	}
}

func TestLastSongScrollsClearOfTheBars(t *testing.T) {
	for _, tablet := range []bool{false, true} {
		t.Run(pick(tablet, "tablet", "phone"), func(t *testing.T) {
			store := newStore(t)
			list := songs(100)
			store.Songs.Set(list)
			a := newApp(store, tablet, &fakeHost{})
			tester := ui.NewTester(pick(tablet, a.tabletView, a.libraryPage), 402, 874)
			defer tester.Close()
			tester.SetInsets(59, 0, 83, 0)
			tester.Advance(time.Second)
			sing(store, &list[0]) // The bar comes as the list is there already.
			tester.Advance(time.Second)
			for range 3 {
				tester.Scroll(ui.Point{X: 200, Y: 400}, 0, 10000)
				tester.Advance(time.Second)
			}
			song, _ := tester.Find("Song 99, Singer, Original")
			bar, _ := tester.Find("Playback controls")
			if gap := bar.Y - song.Y - song.H; song.H == 0 || gap < 16 || gap > 24 {
				t.Errorf("the last song is %v, the bar %v", song, bar)
			}
		})
	}
}

func TestTabletKeepsItsPlaceBetweenLayouts(t *testing.T) {
	store := newStore(t)
	list := songs(300)
	store.Songs.Set(list)
	sing(store, &list[0])
	a := newApp(store, true, &fakeHost{})
	tester := ui.NewTester(a.tabletView, 1133, 744)
	defer tester.Close()
	tester.Advance(time.Second)
	if !tester.HasExactText("First line") {
		t.Errorf("no lyrics beside the list: %q", tester.Texts())
	}
	tester.Scroll(ui.Point{X: 400, Y: 400}, 0, 100*66+20)
	tester.Advance(time.Second)
	// first returns the song at the top of a list that starts at under.
	first := func(under float32) string {
		best, top := "", float32(1e9)
		for _, title := range titles(tester) {
			if r, ok := tester.Find(title); ok && r.Y+r.H > under && r.Y < top {
				best, top = title, r.Y
			}
		}
		return best
	}
	want := first(0)
	if want == "" || want == "Song 0" {
		t.Fatalf("scrolled to %q", want)
	}
	for _, size := range [][2]float32{{744, 1133}, {402, 1133}, {744, 1133}, {1133, 744}} {
		tester.Resize(size[0], size[1])
		tester.Advance(time.Second)
		if got := first(pick(size[0] < compactFrom, float32(56), 0)); got != want {
			t.Errorf("%v wide starts with %q, want %q", size[0], got, want)
		}
	}
}

func TestTabletKeepsClearOfTheWindowControls(t *testing.T) {
	store := newStore(t)
	list := songs(300)
	store.Songs.Set(list)
	sing(store, &list[0])
	a := newApp(store, true, &fakeHost{})
	tester := ui.NewTester(a.tabletView, 1133, 744)
	defer tester.Close()
	tops := func(width, height float32) (title, tab float32) {
		tester.Resize(width, height)
		tester.Advance(time.Second)
		heading, _ := tester.AccessByRole(ui.RoleHeading, "Library")
		button, ok := tester.AccessByRole(ui.RoleButton, "Library")
		if !ok {
			button.Bounds.Y = 0
		}
		return heading.Bounds.Y, button.Bounds.Y
	}
	title, tab := tops(1133, 744)
	for _, width := range []float32{1100, 740} {
		if smallTitle, smallTab := tops(width, 700); smallTitle != title || smallTab != tab+controlsHeight {
			t.Errorf("%v wide the title is at %v and the sidebar at %v, full screen at %v and %v", width, smallTitle, smallTab, title, tab)
		}
	}
	if narrow, _ := tops(402, 700); narrow < title+controlsHeight-4 {
		t.Errorf("in a narrow window the title is at %v", narrow)
	}
}

func TestLyricsLineUpWithTheCover(t *testing.T) {
	store := newStore(t)
	list := songs(1)
	store.Songs.Set(list)
	sing(store, &list[0])
	tester := ui.NewTester(newApp(store, true, &fakeHost{}).tabletView, 1133, 744)
	defer tester.Close()
	for _, width := range []float32{1133, 744} {
		tester.Resize(width, 744)
		tester.Advance(time.Second)
		_, _, lyrics := LayoutFor(true, width).Columns(width)
		cover := width - lyrics + pick(width >= wideFrom, float32(28), 20)
		if line, ok := tester.Find("First line"); !ok || line.X < cover-1 || line.X > cover+1 {
			t.Errorf("%v wide the lyrics start at %v, the cover at %v", width, line.X, cover)
		}
	}
}

func TestSongsStayHiddenBelowAToast(t *testing.T) {
	for _, tablet := range []bool{false, true} {
		for _, playing := range []bool{false, true} {
			t.Run(fmt.Sprintf("tablet=%v playing=%v", tablet, playing), func(t *testing.T) {
				store := newStore(t)
				list := songs(100)
				store.Songs.Set(list)
				if playing {
					sing(store, &list[0])
				}
				a := newApp(store, tablet, &fakeHost{})
				tester := ui.NewTester(pick(tablet, a.tabletView, a.libraryPage), 402, 791)
				defer tester.Close()
				tester.SetDark(true)
				tester.Advance(time.Second)
				// songsAt reports whether songs show from y to y+h, between the corners of the bars.
				songsAt := func(y, h float32) bool {
					picture := tester.Image()
					scale := float32(picture.Rect.Dx()) / 402
					for row := int(y * scale); row < int((y+h)*scale); row++ {
						for x := int(40 * scale); x < int(360*scale); x++ {
							if picture.RGBAAt(x, row) != picture.RGBAAt(int(40*scale), row) {
								return true
							}
						}
					}
					return false
				}
				store.Toasts.Set([]state.ToastNotification{{ID: "toast", Kind: state.ToastWarning, Title: "Added"}})
				tester.Advance(time.Second)
				toast, ok := tester.AccessByRole(ui.RoleAlert, "Added")
				if !ok {
					t.Fatal("no toast")
				}
				box := toast.Bounds
				if songsAt(box.Y+box.H+1, 6) {
					t.Error("songs show below the toast")
				}
				if !songsAt(box.Y-80, 60) {
					t.Error("no songs show above the toast")
				}
				store.Toasts.Set(nil)
				tester.Advance(time.Second)
				if !songsAt(box.Y-16, box.H) {
					t.Error("the songs stay hidden once the toast is gone")
				}
			})
		}
	}
}

func TestSongsUnderTheFadesTakeTouches(t *testing.T) {
	store, h := newStore(t), &fakeHost{}
	store.Songs.Set(songs(100))
	tester := ui.NewTester(newApp(store, false, h).libraryPage, 402, 791)
	defer tester.Close()
	tester.Advance(time.Second)
	tester.ClickAt(ui.Point{X: 200, Y: 780})
	tester.Advance(time.Second)
	if !slices.Contains(h.asked, "lyrics") {
		t.Error("a song under the fade does not open")
	}
}

func TestTabletSidebarAndState(t *testing.T) {
	store := newStore(t)
	store.Songs.Set(songs(4))
	store.SeparationProgress.Set(separated())
	store.Playlists.Set([]model.Playlist{{ID: "p", Name: "Friday"}})
	a := newApp(store, true, &fakeHost{})
	tester := ui.NewTester(a.tabletView, 1133, 744)
	defer tester.Close()
	if !tester.HasExactText("Nothing is playing") {
		t.Errorf("no song shows %q", tester.Texts())
	}
	if tester.HasExactText("Adjustable vocals") {
		t.Error("the wide layout shows the filters")
	}
	click(t, tester, "Friday")
	a.library.tracks.Set([]string{"hash-3"})
	for _, width := range []float32{1133, 800, 402} {
		tester.Resize(width, 900)
		tester.Advance(time.Second)
		if got := titles(tester); !slices.Equal(got, []string{"Song 3"}) {
			t.Errorf("%v wide lists %q", width, got)
		}
	}
	click(t, tester, "Adjustable vocals")
	click(t, tester, "Room")
	if !tester.HasExactText("Rooms aren't available yet") {
		t.Errorf("the tab shows %q", tester.Texts())
	}
	tester.Resize(1133, 744)
	tester.Advance(time.Second)
	if !tester.HasExactText("Rooms aren't available yet") {
		t.Error("the section is lost between layouts")
	}
	a.section.Set(librarySection)
	tester.Advance(time.Second)
	if got := titles(tester); !slices.Equal(got, []string{"Song 1", "Song 2"}) || !tester.HasExactText("Adjustable vocals") {
		t.Errorf("the filter is lost between layouts: %q", tester.Texts())
	}
}

func TestSidebarFollowsThePlaylists(t *testing.T) {
	store := newStore(t)
	store.Playlists.Set([]model.Playlist{{ID: "a", Name: "Friday"}, {ID: "b", Name: "Duets"}})
	tester := ui.NewTester(newApp(store, true, &fakeHost{}).tabletView, 1133, 744)
	defer tester.Close()
	store.Playlists.Set([]model.Playlist{{ID: "a", Name: "Saturday"}, {ID: "c", Name: "Ballads"}})
	tester.Advance(time.Second)
	for name, want := range map[string]bool{"Friday": false, "Duets": false, "Saturday": true, "Ballads": true} {
		if tester.HasExactText(name) != want {
			t.Errorf("%s shows: %v", name, !want)
		}
	}
}

func TestSeekingEndsWithTheSong(t *testing.T) {
	services := newStore(t).Services
	posted := make(chan func(), 16)
	store := state.NewStore(services, func(fn func()) { posted <- fn })
	store.LibraryStatus.Set(state.LibraryStatus{Ready: true})
	list := songs(2)
	store.Songs.Set(list)
	sing(store, &list[0])
	tester := ui.NewTester(newApp(store, true, &fakeHost{}).tabletView, 1133, 744)
	defer tester.Close()
	tester.Advance(time.Second)
	expect := func(when, want string) {
		t.Helper()
		tester.Advance(time.Second)
		if bar, _ := tester.AccessByRole(ui.RoleSlider, "Seek bar"); bar.Value != want {
			t.Errorf("%s the seek bar is at %q, not %q", when, bar.Value, want)
		}
	}
	// No song is loaded, so that every seek fails and says so in a toast.
	seeks := func(wait time.Duration) int {
		for timeout := time.After(wait); ; {
			select {
			case fn := <-posted:
				fn()
				if n := len(store.Toasts.Peek()); n > 0 {
					return n
				}
			case <-timeout:
				return 0
			}
		}
	}
	bar, _ := tester.AccessByRole(ui.RoleSlider, "Seek bar")
	at := func(part float32) ui.Point {
		return ui.Point{X: bar.Bounds.X + bar.Bounds.W*part, Y: bar.Bounds.Y + bar.Bounds.H/2}
	}

	tester.FingerDown(at(0.25))
	tester.FingerMove(at(0.5))
	tester.FingerMove(at(0.75))
	store.PlaybackPositionMS.Set(2000)
	expect("held", "1:07 / 1:30")
	next := store.Playback.Peek()
	short := uint64(30000)
	next.SongID, next.DurationMS, next.PositionMS = &list[1].Hash, &short, 1000
	store.ApplyPlaybackSnapshot(next)
	expect("in the next song", "0:01 / 0:30")
	tester.FingerMove(at(0.5))
	expect("moved in the next song", "0:01 / 0:30")
	tester.FingerUp(at(0.5))
	expect("let go in the next song", "0:01 / 0:30")
	if seeks(300*time.Millisecond) != 0 {
		t.Error("letting go moved the next song")
	}

	tester.FingerDown(at(0.25))
	tester.FingerMove(at(0.5))
	tester.FingerUp(at(0.5))
	if seeks(5*time.Second) == 0 {
		t.Error("letting go did not move the song")
	}
}

func TestLyricsCardIsAccessible(t *testing.T) {
	store := newStore(t)
	list := songs(1)
	store.Songs.Set(list)
	sing(store, &list[0])
	store.PlaybackPositionMS.Set(45000)
	tester := ui.NewTester(newApp(store, true, &fakeHost{}).tabletView, 1133, 744)
	defer tester.Close()
	tester.Advance(time.Second)
	bar, ok := tester.AccessByRole(ui.RoleSlider, "Seek bar")
	if !ok || bar.Value != "0:45 / 1:30" || bar.Bounds.H < touch {
		t.Errorf("seek bar is %+v", bar)
	}
	for name, size := range map[string]float32{"Start over": 48, "Sound": 48, "Pause": 64, "Next": 48} {
		if button, ok := tester.AccessByRole(ui.RoleButton, name); !ok || button.Bounds.W != size || button.Bounds.H != size {
			t.Errorf("%s is %+v", name, button)
		}
	}
}

func TestSettings(t *testing.T) {
	store, h := newStore(t), &fakeHost{}
	tester := ui.NewTester(newApp(store, false, h).settingsPage, 390, 844)
	defer tester.Close()
	if !tester.HasExactText("1.2.3") || !tester.HasExactText(license) {
		t.Errorf("settings show %q", tester.Texts())
	}
	click(t, tester, "Light")
	if store.ThemePreference.Peek() != config.ThemeLight {
		t.Error("the appearance is not kept")
	}
	for _, shown := range []bool{false, true} {
		click(t, tester, "Show pronunciation")
		if store.LyricsRomanization.Peek() != shown {
			t.Errorf("romanization is shown: %v, want %v", !shown, shown)
		}
	}
	click(t, tester, "Language")
	click(t, tester, "Deutsch")
	if want := []string{"appearance light", "language de"}; !slices.Equal(h.asked, want) {
		t.Errorf("asked for %q, want %q", h.asked, want)
	}
	store.Services.I18n.SetLocale("de")
	store.Locale.Set("de")
	tester.Advance(time.Second)
	if !tester.HasExactText("Sprache") {
		t.Errorf("in German settings show %q", tester.Texts())
	}
}
