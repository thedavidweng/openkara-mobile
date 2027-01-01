package drive

import (
	"context"
	"database/sql"
	"errors"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/thedavidweng/openkara/internal/cache"
	"github.com/thedavidweng/openkara/internal/library"
)

const snapshot = cache.LibraryDatabaseFilename

// Open requires a fresh private directory. Desktop publishes a standalone
// SQLite snapshot (including lyrics), not the local marker or a WAL.
func (c *Client) Open(ctx context.Context, folderID, dir string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	if len(entries) != 0 {
		return fs.ErrExist
	}
	f, err := os.CreateTemp(dir, ".snapshot-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = c.download(ctx, folderID, snapshot, 256<<20, f)
	closeErr := f.Close()
	if errors.Is(err, errNoEntry) {
		return ErrNoDatabase
	}
	if errors.Is(err, ErrMissing) {
		return ErrUnreadable
	}
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err = validate(ctx, f.Name()); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if errors.Is(err, ErrVersion) {
			return ErrVersion
		}
		return ErrUnreadable
	}
	root, err := library.CreateRoot(dir)
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), root.DBPath())
}

func database(path, mode string) (*cache.DB, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	uri := url.URL{Scheme: "file", Path: abs, RawQuery: "mode=" + mode + "&_pragma=trusted_schema(0)&_pragma=busy_timeout(3000)"}
	raw, err := sql.Open("sqlite", uri.String())
	if err != nil {
		return nil, err
	}
	raw.SetMaxOpenConns(1)
	return &cache.DB{DB: raw}, nil
}

func safe(p *string, dirs ...string) bool {
	if p == nil || *p == "" {
		return true
	}
	if !fs.ValidPath(*p) || strings.ContainsAny(*p, "\\\x00") || strings.Count(*p, "/") > 8 {
		return false
	}
	for _, dir := range dirs {
		if strings.HasPrefix(*p, dir+"/") {
			return true
		}
	}
	return false
}

func stemPaths(s *cache.StemCacheEntry) []*string {
	return []*string{&s.VocalsPath, &s.AccompPath, s.DrumsPath, s.BassPath, s.OtherPath}
}

func validate(ctx context.Context, path string) error {
	db, err := database(path, "rw")
	if err != nil {
		return err
	}
	defer db.Close()
	var version, count int
	var check string
	if db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version) != nil || version < 0 {
		return ErrUnreadable
	}
	if version > 11 {
		return ErrVersion
	}
	if db.QueryRowContext(ctx, "PRAGMA quick_check(1)").Scan(&check) != nil || check != "ok" ||
		db.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_schema WHERE type='table' AND name IN ('songs','lyrics','stems')").Scan(&count) != nil || count != 3 {
		return ErrNotLibrary
	}
	// Validate desktop additions before migration can recreate missing tables.
	if version >= 10 {
		if _, err = db.GetLyrics(ctx, ""); err != nil {
			return err
		}
		if _, err = db.LyricsCandidates(ctx, ""); err != nil {
			return err
		}
	}
	if version == 11 {
		if _, err = db.ExecContext(ctx, `SELECT language_tag_read,language_lyrics FROM songs LIMIT 0;
 SELECT song_hash,origin,language,position FROM song_languages LIMIT 0`); err != nil {
			return err
		}
	} else if err := db.Migrate(ctx); err != nil {
		return err
	}
	if _, err = db.GetSong(ctx, ""); err != nil {
		return err
	}
	songs, err := db.ListSongManagedAssets(ctx)
	if err != nil {
		return err
	}
	for i := range songs {
		s := &songs[i]
		if !fs.ValidPath(s.Hash) || s.Hash == "." || strings.ContainsAny(s.Hash, "/\\\x00") || !safe(s.FilePath, "media", "media-g") || !safe(s.CdgPath, "media-g") || !safe(s.ArtworkThumbPath, "artwork") || !safe(&s.ArtworkPreviewPath, "artwork") {
			return ErrNotLibrary
		}
	}
	stems, err := db.ListStems(ctx)
	if err != nil {
		return err
	}
	for i := range stems {
		for _, p := range stemPaths(&stems[i]) {
			if !safe(p, "stems") {
				return ErrNotLibrary
			}
		}
	}
	return db.Close()
}

// Prepare resolves only the requested song's managed paths. A missing
// optional stem must not prevent playback of the original recording.
func (c *Client) Prepare(ctx context.Context, folderID, dir, songID string) error {
	db, err := database(filepath.Join(dir, snapshot), "ro")
	if err != nil {
		return err
	}
	defer db.Close()
	song, err := db.GetSong(ctx, songID)
	if err != nil {
		return err
	}
	if song == nil || song.FilePath == nil || *song.FilePath == "" {
		return ErrMissing
	}
	stems, err := db.GetStems(ctx, songID)
	if err != nil {
		return err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	if !safe(song.FilePath, "media", "media-g") || !safe(song.CdgPath, "media-g") {
		return ErrNotLibrary
	}
	for _, p := range []*string{song.FilePath, song.CdgPath} {
		if p != nil && *p != "" {
			if err := c.asset(ctx, folderID, root, *p); err != nil {
				return err
			}
		}
	}
	if stems != nil {
		for _, p := range stemPaths(stems) {
			if !safe(p, "stems") {
				return ErrNotLibrary
			}
			if p != nil && *p != "" {
				if err := c.asset(ctx, folderID, root, *p); err != nil && !errors.Is(err, ErrMissing) {
					return err
				}
			}
		}
	}
	return ctx.Err()
}

func (c *Client) asset(ctx context.Context, id string, root *os.Root, path string) error {
	if st, err := root.Lstat(path); err == nil && st.Mode().IsRegular() && st.Size() > 0 {
		return nil
	}
	f, err := os.CreateTemp(root.Name(), ".asset-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = c.download(ctx, id, path, 256<<20, f)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err := root.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return root.Rename(filepath.Base(f.Name()), path)
}
