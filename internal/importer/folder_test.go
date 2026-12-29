package importer

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/thedavidweng/openkara/internal/cache"
)

func folderFixture(t *testing.T) (src, dst string, db *cache.DB) {
	t.Helper()
	src = t.TempDir()
	dst = filepath.Join(t.TempDir(), "copy")
	if err := os.Mkdir(filepath.Join(src, "media"), 0o700); err != nil {
		t.Fatal(err)
	}
	for p, b := range map[string]string{markerName: `{"identifier":"com.openkara.library","version":1}`, "media/song": "song", "unrelated": "private"} {
		if err := os.WriteFile(filepath.Join(src, p), []byte(b), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	db, err := cache.Open(filepath.Join(src, dbName))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if _, err = db.Exec(`INSERT INTO songs(hash,file_path,imported_at) VALUES('id','media/song',1)`); err != nil {
		t.Fatal(err)
	}
	return src, dst, db
}

func TestCopyFolderWAL(t *testing.T) {
	src, dst, _ := folderFixture(t)
	var done, total int64
	n, err := CopyFolder(t.Context(), src, dst, func(d, m int64) {
		if d < done || d > m || total != 0 && m != total {
			t.Fatal(d, m)
		}
		done, total = d, m
	})
	if err != nil || n != 1 || done != total || done == 0 {
		t.Fatal(n, err, done, total)
	}
	if _, err = os.Stat(filepath.Join(dst, "unrelated")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	if _, err = os.Stat(filepath.Join(src, "artwork")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("modified source")
	}
	if _, err = os.Stat(filepath.Join(src, dbName+"-wal")); err != nil {
		t.Fatal(err)
	}
}

func TestCopyFolderFailure(t *testing.T) {
	for name, want := range map[string]error{"cancel": context.Canceled, "missing": ErrDamaged, "escape": ErrDamaged, "link": ErrDamaged, "invalid": ErrInvalid, "future": ErrNewer, "corrupt": ErrDamaged} {
		t.Run(name, func(t *testing.T) {
			src, dst, db := folderFixture(t)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			var err error
			switch name {
			case "missing":
				err = os.Remove(filepath.Join(src, "media", "song"))
			case "escape":
				_, err = db.Exec(`UPDATE songs SET file_path='media/../openkara.db'`)
			case "link":
				err = os.Symlink("song", filepath.Join(src, "media", "link"))
			case "invalid":
				err = os.Remove(filepath.Join(src, markerName))
			case "future":
				_, err = db.Exec(`PRAGMA user_version=999`)
			case "corrupt":
				err = db.Close()
				if err == nil {
					err = os.WriteFile(filepath.Join(src, dbName), []byte("broken"), 0o600)
				}
			}
			if err != nil {
				t.Fatal(err)
			}
			_, err = CopyFolder(ctx, src, dst, func(done, total int64) {
				if done > 0 && name == "cancel" {
					cancel()
				}
			})
			if !errors.Is(err, want) {
				t.Fatalf("got %v want %v", err, want)
			}
			if _, err = os.Stat(dst); !errors.Is(err, os.ErrNotExist) {
				t.Fatal("left staging folder")
			}
		})
	}
}

func TestFolderSpace(t *testing.T) {
	var space *SpaceError
	if !errors.As(checkFolderSpace(256, 128), &space) || space.Needed != 256 || space.Available != 128 {
		t.Fatal(space)
	}
	if err := checkFolderSpace(128, 128); err != nil {
		t.Fatal(err)
	}
}
