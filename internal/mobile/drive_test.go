package mobile

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/thedavidweng/openkara/internal/library"
	"github.com/thedavidweng/openkara/internal/model"
	"github.com/thedavidweng/openkara/internal/ui/state"
	"github.com/thedavidweng/openkara/mobile/internal/drive"
	"github.com/thedavidweng/openkara/mobile/internal/driveauth"
)

func driveApp(t *testing.T) (app *App, cleanup func()) {
	t.Helper()
	t.Setenv("TMPDIR", t.TempDir())
	app = newApp(newStore(t), false, &fakeHost{})
	posts := make(chan func(), 10)
	app.imp.post = func(fn func()) { posts <- fn }
	return app, func() {
		t.Helper()
		select {
		case fn := <-posts:
			fn()
		case <-time.After(5 * time.Second):
			t.Fatal("Drive worker did not finish")
		}
	}
}

func TestDriveImportConsentAndCancel(t *testing.T) {
	a, _ := driveApp(t)
	viewer := ui.NewTester(a.libraryPage, 390, 844)
	defer viewer.Close()
	click(t, viewer, "Import")
	click(t, viewer, "Connect Google Drive")
	if !viewer.HasExactText(a.drive.text("privacy")) {
		t.Fatalf("missing consent: %q", viewer.Texts())
	}
	click(t, viewer, "Cancel")
	if a.drive.panel.Peek() || a.drive.connected {
		t.Fatal("canceled before authorization")
	}
}

type driveFolders struct {
	driveReader
	requested chan string
}

func (f driveFolders) Folders(ctx context.Context, id string) ([]drive.Folder, error) {
	f.requested <- id
	return nil, nil
}

func TestDriveFoldersSelectByID(t *testing.T) {
	a, next := driveApp(t)
	requests := make(chan string, 1)
	d := a.drive
	d.driveReader = driveFolders{requested: requests}
	d.connected = true
	d.show(&drivePage{folders: []drive.Folder{{ID: "first", Name: "Music"}, {ID: "second", Name: "Music"}}})
	viewer := ui.NewTester(a.libraryPage, 390, 844)
	defer viewer.Close()
	viewer.Advance(time.Second)
	click(t, viewer, "Music · 2")
	next()
	viewer.Advance(time.Second)
	if id := <-requests; id != "second" {
		t.Fatalf("selected %s", id)
	}
	if !viewer.HasExactText("Use this library") {
		t.Fatalf("folder sheet: %q", viewer.Texts())
	}
	click(t, viewer, "Back")
	next()
	if id := <-requests; id != "" {
		t.Fatal("back did not list root")
	}
}

func TestDriveStaleCompletion(t *testing.T) {
	a, next := driveApp(t)
	d := a.drive
	finish := make(chan struct{})
	success, discard := 0, 0
	d.run(&drivePage{}, func(context.Context) error { <-finish; return nil }, func() { success++ }, func() { discard++ })
	d.close()
	d.start()
	close(finish)
	next()
	if success != 0 || discard != 1 || !d.panel.Peek() {
		t.Fatalf("stale result applied: %d, %d", success, discard)
	}
}

func TestDriveErrorMapping(t *testing.T) {
	for err, key := range map[error]string{drive.ErrForbidden: "forbidden", driveauth.ErrOffline: "offline", drive.ErrOffline: "offline", driveauth.ErrCanceled: "", driveauth.ErrAuth: "auth", drive.ErrMissing: "missing", drive.ErrNotLibrary: "notLibrary", errors.New("private details"): "failed"} {
		if got := driveProblem(err); got != key {
			t.Errorf("got %q want %q", got, key)
		}
	}
}

func TestDriveActivationAndDisconnect(t *testing.T) {
	a, next := driveApp(t)
	d := a.drive
	pending := make(chan func(), 32)
	a.store = state.NewStore(a.store.Services, func(fn func()) { pending <- fn })
	waitReady := func() {
		t.Helper()
		timeout := time.After(5 * time.Second)
		for !a.store.LibraryStatus.Peek().Ready {
			select {
			case fn := <-pending:
				fn()
			case <-timeout:
				t.Fatal("library did not finish refreshing")
			}
		}
	}
	local := a.imp.activeID()
	if local == "" {
		t.Fatal("no local library")
	}
	dir := filepath.Join(driveCache(), "snapshot-test")
	if _, err := library.CreateRoot(dir); err != nil {
		t.Fatal(err)
	}
	d.connected = true
	d.activate(drive.Folder{ID: "chosen", Name: "Night"}, dir)
	next()
	next()
	waitReady()
	if !d.active() || a.showImport() || !a.imp.manyLibraries() {
		t.Fatal("Drive must be read-only and switchable")
	}
	d.disconnect = func(context.Context) error { return nil }
	d.forget()
	next()
	next()
	waitReady()
	if d.active() || a.imp.activeID() != local || d.selected.Peek().ID != "" {
		t.Fatal("did not restore local library")
	}
	for _, p := range []string{dir, d.bookmark()} {
		if _, err := os.Stat(p); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("did not remove %s", p)
		}
	}
	if a.store.Playback.Peek().State == model.PlaybackPlaying {
		t.Fatal("playback survived disconnect")
	}
}
