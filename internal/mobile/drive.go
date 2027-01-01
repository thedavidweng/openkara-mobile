package mobile

import (
	"context"
	"errors"
	"os"
	"sync"

	"github.com/egoist/mygo/ui"
	"github.com/thedavidweng/openkara/internal/model"
	"github.com/thedavidweng/openkara/mobile/internal/drive"
	"github.com/thedavidweng/openkara/mobile/internal/driveauth"
)

type driveReader interface {
	Folders(context.Context, string) ([]drive.Folder, error)
	Open(context.Context, string, string) error
	Prepare(context.Context, string, string, string) error
}
type driveSource struct {
	driveReader
	authorize, disconnect func(context.Context) error
}

type drivePage struct {
	comparison              *comparison
	path, folders           []drive.Folder
	loading, problem, title string
	retry                   func()
}

type driveUI struct {
	app *App
	driveSource
	panel     *ui.Signal[bool]
	page      *ui.Signal[drivePage]
	selected  *ui.Signal[drive.Folder]
	connected bool
	cancel    context.CancelFunc
	// A single writer per scratch tree. A canceled download must finish unwinding
	// before disconnect can delete files or a second preparation can write them.
	files sync.Mutex
}

func newDrive(a *App) *driveUI {
	d := &driveUI{app: a, panel: ui.NewSignal(false), page: ui.NewSignalFunc(drivePage{}, nil), selected: ui.NewSignal(drive.Folder{}), driveSource: driveSource{drive.New(driveauth.Token), driveauth.Authorize, driveauth.Disconnect}}
	if sampleSource != nil {
		d.driveSource = sampleSource()
	}
	return d
}

// Only populated in builds tagged both sample and drivesample.
var sampleSource func() driveSource

func driveProblem(err error) string {
	switch {
	case errors.Is(err, driveauth.ErrCanceled), errors.Is(err, context.Canceled):
		return ""
	case errors.Is(err, driveauth.ErrConfig):
		return "config"
	case errors.Is(err, driveauth.ErrAuth):
		return "auth"
	case errors.Is(err, driveauth.ErrOffline), errors.Is(err, drive.ErrOffline):
		return "offline"
	case errors.Is(err, drive.ErrForbidden):
		return "forbidden"
	case errors.Is(err, drive.ErrChanged):
		return "changed"
	case errors.Is(err, drive.ErrNoDatabase):
		return "noDatabase"
	case errors.Is(err, drive.ErrUnreadable):
		return "unreadable"
	case errors.Is(err, drive.ErrVersion):
		return "version"
	case errors.Is(err, drive.ErrNotLibrary):
		return "notLibrary"
	case errors.Is(err, drive.ErrMissing):
		return "missing"
	default:
		return "failed"
	}
}

func (d *driveUI) stop() {
	if d.cancel != nil {
		d.cancel()
		d.cancel = nil
	}
}

func (d *driveUI) close() { d.stop(); d.panel.Set(false) }

func (d *driveUI) show(page *drivePage) { d.page.Set(*page); d.panel.Set(true) }

func (d *driveUI) start() {
	d.app.imp.closeChoice()
	d.app.imp.switcher.Set(false)
	if d.connected {
		d.list(nil)
		return
	}
	d.show(&drivePage{})
}

// Only the currently visible operation may commit results. UI state is
// touched exclusively on the main thread, including stale-result disposal.
func (d *driveUI) run(page *drivePage, work func(context.Context) error, success, discard func()) {
	d.stop()
	ctx, cancel := context.WithCancel(context.Background())
	d.cancel = cancel
	d.show(page)
	go func() {
		err := work(ctx)
		d.app.imp.post(func() {
			stale := ctx.Err() != nil || !d.panel.Peek()
			cancel()
			if stale || err != nil {
				if discard != nil {
					discard()
				}
				if stale {
					return
				}
				page.loading = ""
				page.problem = driveProblem(err)
				if page.problem == "" {
					d.close()
					return
				}
				d.page.Set(*page)
				return
			}
			success()
		})
	}()
}

func (d *driveUI) connect() {
	d.run(&drivePage{loading: "connecting", retry: d.connect}, d.authorize, func() { d.connected = true; d.remember(d.selected.Peek()); d.list(nil) }, nil)
}

func (d *driveUI) list(path []drive.Folder) {
	var folders []drive.Folder
	parent := ""
	if len(path) > 0 {
		parent = path[len(path)-1].ID
	}
	d.run(&drivePage{path: path, loading: "loading", retry: func() { d.list(path) }}, func(ctx context.Context) error {
		var err error
		folders, err = d.Folders(ctx, parent)
		return err
	}, func() { d.show(&drivePage{path: path, folders: folders}) }, nil)
}

func (d *driveUI) open(path []drive.Folder) { d.openMode(path, false) }
func (d *driveUI) openMode(path []drive.Folder, force bool) {
	var cmp *comparison
	var auto int

	f := path[len(path)-1]
	var dir string
	d.run(&drivePage{loading: "opening", path: path, retry: func() { d.open(path) }}, func(ctx context.Context) error {
		d.files.Lock()
		defer d.files.Unlock()
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := os.MkdirAll(driveCache(), 0o700); err != nil {
			return err
		}
		var err error
		dir, err = os.MkdirTemp(driveCache(), "snapshot-")
		if err != nil {
			return err
		}
		if reader, ok := d.driveReader.(comparisonReader); ok {
			cmp, auto, err = d.compare(ctx, reader, path, dir, force)
			return err
		}
		if err := d.Open(ctx, f.ID, dir); err != nil {
			return err
		}
		return snapshotLyrics(ctx, dir)
	}, func() {
		if cmp == nil {
			d.activate(f, dir)
			return
		}
		if auto >= 0 {
			d.useCopy(cmp, auto)
			return
		}
		d.show(&drivePage{path: path, comparison: cmp})
	}, func() {
		if dir != "" {
			go os.RemoveAll(dir)
		}
	})
}

func (d *driveUI) prepare(song *model.Song, queue, lyrics bool) {
	a := d.app
	f := d.selected.Peek()
	dir := d.currentDir()
	if dir == "" || f.ID == "" {
		return
	}
	d.run(&drivePage{loading: "preparing", title: a.title(song), retry: func() { d.prepare(song, queue, lyrics) }}, func(ctx context.Context) error {
		d.files.Lock()
		defer d.files.Unlock()
		if err := ctx.Err(); err != nil {
			return err
		}
		return d.Prepare(ctx, f.ID, dir, song.Hash)
	}, func() {
		d.close()
		if d.currentDir() != dir || d.selected.Peek() != f {
			return
		}
		if queue {
			a.enqueueReady(song)
			return
		}
		if a.playReady(song) && lyrics {
			a.host.openLyrics()
		}
	}, nil)
}
