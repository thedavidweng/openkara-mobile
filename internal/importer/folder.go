package importer

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/thedavidweng/openkara/internal/cache"
)

var (
	ErrInvalid = errors.New("not an OpenKara library")
	ErrNewer   = errors.New("library requires a newer OpenKara version")
	ErrDamaged = errors.New("library is damaged or incomplete")
)

type SpaceError struct{ Needed, Available int64 }

func (e *SpaceError) Error() string {
	return fmt.Sprintf("not enough space: need %d bytes, %d available", e.Needed, e.Available)
}
func (e *SpaceError) Unwrap() error { return syscall.ENOSPC }

const (
	markerName = ".openkara-library"
	dbName     = cache.LibraryDatabaseFilename
	maxSchema  = 9 // internal/cache.currentSchemaVersion in openkara v0.33
)

// CopyFolder creates a private staging directory. SQLite only ever opens the
// copy: even a read-only connection to the original can create a WAL index.
func CopyFolder(ctx context.Context, source, destination string, progress func(done, total int64)) (songCount int, err error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	source, err = filepath.Abs(source)
	if err != nil {
		return 0, err
	}
	destination, err = filepath.Abs(destination)
	if err != nil {
		return 0, err
	}
	info, err := os.Lstat(source)
	if err != nil || !info.IsDir() {
		return 0, ErrInvalid
	}
	src, err := os.OpenRoot(source)
	if err != nil {
		return 0, err
	}
	defer src.Close()
	parent, err := filepath.EvalSymlinks(filepath.Dir(destination))
	if err != nil {
		return 0, err
	}
	rootPath, err := filepath.EvalSymlinks(source)
	if err != nil {
		return 0, err
	}
	if rel, e := filepath.Rel(rootPath, parent); e == nil && filepath.IsLocal(rel) {
		return 0, ErrInvalid
	}

	var files []string
	sizes := map[string]int64{}
	var total int64
	for _, name := range []string{markerName, dbName, dbName + "-wal", "media", "media-g", "artwork", "stems"} {
		st, e := src.Lstat(name)
		if errors.Is(e, fs.ErrNotExist) {
			switch name {
			case markerName:
				return 0, ErrInvalid
			case dbName:
				return 0, ErrDamaged
			}
			continue
		}
		if e != nil {
			return 0, e
		}
		dir := name != markerName && name != dbName && name != dbName+"-wal"
		if dir != st.IsDir() || (!dir && !st.Mode().IsRegular()) {
			return 0, ErrDamaged
		}
		err = fs.WalkDir(src.FS(), name, func(p string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if d.IsDir() {
				return nil
			}
			fi, e := d.Info()
			if e != nil {
				return e
			}
			if !fi.Mode().IsRegular() {
				return ErrDamaged
			}
			files = append(files, p)
			sizes[p] = fi.Size()
			total += fi.Size()
			return nil
		})
		if err != nil {
			return 0, err
		}
		if name == markerName {
			if sizes[name] > 65536 {
				return 0, ErrInvalid
			}
			data, e := src.ReadFile(name)
			if e != nil {
				return 0, e
			}
			var m struct {
				Identifier string
				Version    int
			}
			if json.Unmarshal(data, &m) != nil || m.Identifier != "com.openkara.library" || m.Version < 1 {
				return 0, ErrInvalid
			}
			if m.Version > 1 {
				return 0, ErrNewer
			}
		}
	}
	var stat syscall.Statfs_t
	if err := syscall.Statfs(parent, &stat); err != nil {
		return 0, err
	}
	available := int64(stat.Bavail * uint64(stat.Bsize))
	needed := total + sizes[dbName+"-wal"] // room to checkpoint committed WAL pages
	if err := checkFolderSpace(needed, available); err != nil {
		return 0, err
	}
	if err := os.Mkdir(destination, 0o700); err != nil {
		return 0, err
	}
	defer func() {
		if err != nil {
			os.RemoveAll(destination)
			if ctx.Err() != nil {
				err = ctx.Err()
			} else if errors.Is(err, syscall.ENOSPC) {
				err = &SpaceError{needed, available}
			}
		}
	}()
	var done int64
	report := func() {
		if progress != nil {
			progress(done, total)
		}
	}
	report()
	buf := make([]byte, 256<<10)
	for _, p := range files {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		err = copyManaged(ctx, src, p, filepath.Join(destination, p), sizes[p], buf, func(n int) { done += int64(n); report() })
		if err != nil {
			return 0, err
		}
	}
	songCount, err = verifyFolder(ctx, destination)
	if errors.Is(err, ErrNewer) {
		return 0, ErrNewer
	}
	if err != nil {
		return 0, fmt.Errorf("%w: %w", ErrDamaged, err)
	}
	return songCount, ctx.Err()
}

func copyManaged(ctx context.Context, src *os.Root, p, target string, size int64, buf []byte, advance func(int)) (err error) {
	in, err := src.OpenFile(p, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return err
	}
	defer in.Close()
	st, err := in.Stat()
	if err != nil {
		return err
	}
	if !st.Mode().IsRegular() || st.Size() != size {
		return ErrDamaged
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		return err
	}
	out, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	defer func() {
		if e := out.Close(); err == nil {
			err = e
		}
	}()
	for size > 0 {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		n, e := io.ReadFull(in, buf[:min(int64(len(buf)), size)])
		if e != nil {
			return e
		}
		if _, e = out.Write(buf[:n]); e != nil {
			return e
		}
		advance(n)
		size -= int64(n)
	}
	return ctx.Err()
}

func safeAsset(p string, dirs ...string) bool {
	if p == "" {
		return true
	}
	if !fs.ValidPath(p) || strings.ContainsAny(p, "\\\x00") {
		return false
	}
	for _, dir := range dirs {
		if strings.HasPrefix(p, dir+"/") {
			return true
		}
	}
	return false
}

func verifyFolder(ctx context.Context, dir string) (int, error) {
	path, err := filepath.Abs(filepath.Join(dir, dbName))
	if err != nil {
		return 0, err
	}
	uri := url.URL{Scheme: "file", Path: path, RawQuery: "mode=rw"}
	raw, err := sql.Open("sqlite", uri.String())
	if err != nil {
		return 0, err
	}
	defer raw.Close()
	raw.SetMaxOpenConns(1)
	db := &cache.DB{DB: raw}
	var v int
	if err := db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&v); err != nil {
		return 0, err
	}
	if v > maxSchema {
		return 0, ErrNewer
	}
	var result string
	if err := db.QueryRowContext(ctx, "PRAGMA integrity_check").Scan(&result); err != nil {
		return 0, err
	}
	if result != "ok" {
		return 0, ErrDamaged
	}
	// Reject unrelated databases before shared migrations can create empty tables.
	if err := db.QueryRowContext(ctx, "SELECT name FROM sqlite_schema WHERE type='table' AND name='songs'").Scan(&result); err != nil {
		return 0, err
	}
	if err := db.Migrate(ctx); err != nil {
		return 0, err
	}
	songs, err := db.ListSongManagedAssets(ctx)
	if err != nil {
		return 0, err
	}
	for i := range songs {
		s := &songs[i]
		if ctx.Err() != nil {
			return 0, ctx.Err()
		}
		if !fs.ValidPath(s.Hash) || s.Hash == "." || strings.ContainsAny(s.Hash, "/\\\x00") ||
			!safeAsset(s.ArtworkPreviewPath, "artwork") ||
			s.ArtworkThumbPath != nil && !safeAsset(*s.ArtworkThumbPath, "artwork") ||
			s.CdgPath != nil && !safeAsset(*s.CdgPath, "media-g") {
			return 0, ErrDamaged
		}
		if s.FilePath == nil || *s.FilePath == "" {
			if s.IsRemote() {
				continue
			}
			return 0, ErrDamaged
		}
		if !safeAsset(*s.FilePath, "media", "media-g") {
			return 0, ErrDamaged
		}
		st, e := os.Lstat(filepath.Join(dir, *s.FilePath))
		if e != nil || !st.Mode().IsRegular() || st.Size() == 0 {
			return 0, ErrDamaged
		}
	}
	stems, err := db.ListStems(ctx)
	if err != nil {
		return 0, err
	}
	for _, s := range stems {
		for _, p := range []*string{&s.VocalsPath, &s.AccompPath, s.DrumsPath, s.BassPath, s.OtherPath} {
			if p != nil && !safeAsset(*p, "stems") {
				return 0, ErrDamaged
			}
		}
	}
	return len(songs), raw.Close()
}

func checkFolderSpace(needed, available int64) error {
	if needed > available {
		return &SpaceError{needed, available}
	}
	return nil
}
