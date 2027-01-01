//go:build sample && drivesample

package mobile

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"

	"github.com/thedavidweng/openkara/internal/cache"
	"github.com/thedavidweng/openkara/internal/library"
	"github.com/thedavidweng/openkara/mobile/internal/drive"
	"github.com/thedavidweng/openkara/mobile/internal/driveauth"
)

// UseDriveFixture is deliberately absent from ordinary sample and release builds.
func UseDriveFixture(files fs.FS) {
	sampleSource = func() driveSource {
		f := &fixture{files: files}
		return driveSource{f, func(ctx context.Context) error { return delay(ctx, 1100) }, func(context.Context) error { return nil }}
	}
}

type fixture struct {
	files                         fs.FS
	expired, offline, interrupted atomic.Bool
}

func delay(ctx context.Context, ms time.Duration) error {
	select {
	case <-time.After(ms * time.Millisecond):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (f *fixture) Folders(ctx context.Context, parent string) ([]drive.Folder, error) {
	if err := delay(ctx, 250); err != nil {
		return nil, err
	}
	switch parent {
	case "":
		return []drive.Folder{{ID: "music", Name: "Music"}, {ID: "shared", Name: "Shared"}, {ID: "photos", Name: "Photos"}, {ID: "trip", Name: "Road trip"}, {ID: "archive", Name: "Archive"}, {ID: "instrumental", Name: "Instrumentals"}, {ID: "expired", Name: "Old account"}, {ID: "subway", Name: "Subway"}}, nil
	case "music":
		return []drive.Folder{{ID: "friday", Name: "Friday Night"}, {ID: "empty", Name: "Friday Night"}}, nil
	case "shared":
		return nil, drive.ErrForbidden
	case "expired":
		if !f.expired.Swap(true) {
			return nil, driveauth.ErrAuth
		}
	}
	return nil, nil
}

func (f *fixture) Open(ctx context.Context, id, dir string) error {
	if err := delay(ctx, 750); err != nil {
		return err
	}
	switch id {
	case "music", "photos":
		return drive.ErrNotLibrary
	case "trip":
		if !f.offline.Swap(true) {
			return drive.ErrOffline
		}
	}
	root, err := library.CreateRoot(dir)
	if err != nil {
		return err
	}
	if id != "empty" {
		b, err := fs.ReadFile(f.files, "openkara.db")
		if err != nil {
			return err
		}
		if err = os.WriteFile(root.DBPath(), b, 0o600); err != nil {
			return err
		}
	}
	db, err := cache.Open(root.DBPath())
	if err != nil {
		return err
	}
	defer db.Close()
	if id == "instrumental" {
		_, err = db.ExecContext(ctx, "DELETE FROM lyrics")
		if err != nil {
			return err
		}
	}
	if id != "empty" {
		art, err := fs.Sub(f.files, "artwork")
		if err != nil {
			return err
		}
		return os.CopyFS(filepath.Join(dir, "artwork"), art)
	}
	return nil
}

func (f *fixture) Prepare(ctx context.Context, id, dir, song string) error {
	if err := delay(ctx, 800); err != nil {
		return err
	}
	if id == "archive" {
		return drive.ErrMissing
	}
	if id == "subway" && !f.interrupted.Swap(true) {
		return drive.ErrOffline
	}
	if !fs.ValidPath(song) || filepath.Base(song) != song || song == "." {
		return drive.ErrMissing
	}
	path := "media/" + song + ".ogg"
	b, err := fs.ReadFile(f.files, path)
	if err != nil {
		return drive.ErrMissing
	}
	if err = os.WriteFile(filepath.Join(dir, path), b, 0o600); err != nil {
		return err
	}
	stems, err := fs.Sub(f.files, "stems/"+song)
	if err != nil {
		return err
	}
	names, err := fs.ReadDir(stems, ".")
	if err != nil {
		return nil
	}
	target := filepath.Join(dir, "stems", song)
	if err = os.MkdirAll(target, 0o700); err != nil {
		return err
	}
	for _, name := range names {
		if err = ctx.Err(); err != nil {
			return err
		}
		data, e := fs.ReadFile(stems, name.Name())
		if e != nil {
			return e
		}
		if e = os.WriteFile(filepath.Join(target, name.Name()), data, 0o600); e != nil {
			return e
		}
	}
	return nil
}
