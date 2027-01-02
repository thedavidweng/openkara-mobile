//go:build sample && drivesample

package mobile

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	core "github.com/thedavidweng/openkara/internal/app"
	"github.com/thedavidweng/openkara/internal/audio"
	"github.com/thedavidweng/openkara/internal/cache"
	"github.com/thedavidweng/openkara/internal/credentials"
	"github.com/thedavidweng/openkara/internal/ui/state"
	"github.com/thedavidweng/openkara/mobile/internal/drive"
)

func TestDriveFixtureOnDemandPlayback(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	source := testFixture(t)
	f := source.driveReader
	data := t.TempDir()
	dir := filepath.Join(data, "library")
	ctx := t.Context()
	if err := f.Open(ctx, "instrumental", dir); err != nil {
		t.Fatal(err)
	}
	if err := snapshotLyrics(ctx, dir); err != nil {
		t.Fatal(err)
	}
	factory, players := audio.NewHeadlessPlayerFactory()
	rt, err := core.NewRuntime(ctx, core.RuntimeOptions{Credentials: credentials.NewMemoryStore(), AppDataDir: data, LibraryRoot: dir, PlayerFactory: factory})
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close()
	songs, err := rt.Services.Library.ListSongs(ctx)
	if err != nil || len(songs) == 0 {
		t.Fatalf("list: %v", err)
	}
	id := songs[0].Hash
	for _, folder := range []string{"stems", "media"} {
		if files, err := os.ReadDir(filepath.Join(dir, folder)); err != nil || len(files) != 0 {
			t.Fatalf("unexpected download: %v", err)
		}
	}
	if err = f.Prepare(ctx, "instrumental", dir, id); err != nil {
		t.Fatal(err)
	}
	playback, err := rt.Services.Audio.Load(ctx, id, 0, true)
	if err != nil || !playback.HasStems {
		t.Fatalf("stems=%v err=%v", playback.HasStems, err)
	}
	lyrics, err := rt.Services.Lyrics.Lyrics(ctx, id, nil)
	if err != nil || len(lyrics.Lines) != 0 || lyrics.SongID != id {
		t.Fatalf("missing lyrics: %v", err)
	}

	// Keep the playing local library selected until a new snapshot is committed.
	pending := make(chan func(), 64)
	post := func(fn func()) { pending <- fn }
	host := &fakeHost{}
	a := newApp(state.NewStore(rt.Services, post), false, host)
	a.imp.post = post
	d := a.drive
	d.driveSource = source
	local := a.imp.activeID()
	drainUntil := func(done func() bool) {
		t.Helper()
		deadline := time.After(10 * time.Second)
		for !done() {
			select {
			case fn := <-pending:
				fn()
			case <-deadline:
				t.Fatal("timed out waiting for main-thread response")
			}
		}
	}
	selected := []drive.Folder{{ID: "subway", Name: "Subway"}}
	originalPlayers := len(players())
	for _, begin := range []func(){d.connect, func() { d.open(selected) }} {
		begin()
		d.close()
		// Wait for the canceled operation to return, not just for the sheet to close.
		select {
		case fn := <-pending:
			fn()
		case <-time.After(5 * time.Second):
			t.Fatal("canceled fixture did not finish")
		}
		current, err := rt.Services.Audio.Snapshot(ctx)
		if err != nil || !current.IsPlaying || current.SongID == nil || *current.SongID != id || len(players()) != originalPlayers || a.imp.activeID() != local || d.panel.Peek() {
			t.Fatal("cancel interrupted local playback or switched library")
		}
	}
	d.connected = true
	d.open(selected)
	drainUntil(func() bool { return d.active() && a.store.LibraryStatus.Peek().Ready })
	remote := a.store.Songs.Peek()
	if len(remote) == 0 {
		t.Fatal("no songs after opening Subway")
	}
	host.asked = nil
	before := len(players())
	a.play(&remote[0], true)
	drainUntil(func() bool { return d.page.Peek().loading == "" })
	failed := d.page.Peek()
	if failed.problem != "offline" || failed.retry == nil || len(players()) != before || len(host.asked) != 0 {
		t.Fatal("offline request should offer retry without starting playback")
	}
	failed.retry()
	drainUntil(func() bool { return !d.panel.Peek() && a.opening.Peek() == nil })
	current, err := rt.Services.Audio.Snapshot(ctx)
	if err != nil || current.SongID == nil || *current.SongID != remote[0].Hash || !current.IsPlaying || len(players()) != before+1 || len(host.asked) != 1 || host.asked[0] != "lyrics" {
		t.Fatalf("retry should start exactly once: players=%d actions=%v err=%v", len(players())-before, host.asked, err)
	}
}

func testFixture(t *testing.T) driveSource {
	t.Helper()
	previous := sampleSource
	t.Cleanup(func() { sampleSource = previous })
	UseDriveFixture(os.DirFS("../../sample/library"))
	return sampleSource()
}

func TestDriveFixtureExpiredReconnect(t *testing.T) {
	a, next := driveApp(t)
	d := a.drive
	d.driveSource = testFixture(t)
	d.connected = true
	path := []drive.Folder{{ID: "expired", Name: "Old account"}}
	d.list(path)
	next()
	viewer := ui.NewTester(a.libraryPage, 390, 844)
	defer viewer.Close()
	viewer.Advance(time.Second)
	if d.page.Peek().problem != "auth" || viewer.HasExactText("Retry") {
		t.Fatal("expired access should offer reconnect instead of retry")
	}
	click(t, viewer, "Reconnect")
	next()
	next()
	if !d.connected || len(d.page.Peek().folders) == 0 {
		t.Fatal("reconnect did not restore folder browser")
	}
	d.list(path)
	next()
	if page := d.page.Peek(); page.problem != "" || len(page.path) != 1 || page.path[0].ID != "expired" {
		t.Fatal("reconnected account is still unavailable")
	}
}

func TestDriveFixtureDuplicateLibraries(t *testing.T) {
	source := testFixture(t)
	ctx := t.Context()
	folders, err := source.Folders(ctx, "music")
	if err != nil || len(folders) != 2 || folders[0].Name != "Friday Night" || folders[1].Name != folders[0].Name || folders[0].ID == folders[1].ID {
		t.Fatal("expected two distinct Friday Night folders")
	}
	for i, folder := range folders {
		dir := t.TempDir()
		if err = source.Open(ctx, folder.ID, dir); err != nil {
			t.Fatal(err)
		}
		if err = snapshotLyrics(ctx, dir); err != nil {
			t.Fatal(err)
		}
		db, err := cache.Open(filepath.Join(dir, cache.LibraryDatabaseFilename))
		if err != nil {
			t.Fatal(err)
		}
		var count int
		err = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM songs").Scan(&count)
		db.Close()
		if err != nil || (count == 0) != (i == 1) {
			t.Fatalf("Friday Night %d: songs=%d err=%v", i+1, count, err)
		}
	}
}
