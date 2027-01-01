package drive

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/thedavidweng/openkara/internal/cache"
)

// Reconstruct the pre-language desktop schema on synthetic test data only.
const withoutLanguages = `DROP TABLE song_languages;
DROP INDEX idx_songs_language_tag_unread;
ALTER TABLE songs DROP COLUMN language_tag_read;
ALTER TABLE songs DROP COLUMN language_lyrics;`

func TestDesktopSchemas(t *testing.T) {
	for _, tc := range []struct {
		name    string
		version int
		ddl     string
		valid   bool
	}{
		{"candidates", 10, withoutLanguages, true},
		{"languages", 11, "", true},
		{"missing candidates", 10, withoutLanguages + `DROP TABLE lyrics_candidates;`, false},
		{"missing languages", 11, withoutLanguages, false},
		{"missing lyrics column", 11, `ALTER TABLE lyrics DROP COLUMN lrc;`, false},
		{"unsafe stem", 11, `UPDATE stems SET accomp_path='stems/../outside';`, false},
		{"future", 12, "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			path := filepath.Join(t.TempDir(), snapshot)
			if err := os.WriteFile(path, desktop(t), 0o600); err != nil {
				t.Fatal(err)
			}
			db, err := database(path, "rw")
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			if _, err = db.Exec(tc.ddl + fmt.Sprintf("PRAGMA user_version=%d", tc.version)); err != nil {
				t.Fatal(err)
			}
			if err = db.Close(); err != nil {
				t.Fatal(err)
			}
			err = validate(ctx, path)
			if !tc.valid {
				if err == nil || errors.Is(err, ErrVersion) != (tc.version > 11) {
					t.Fatalf("validation error: %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			db, err = cache.Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			var version int
			if err = db.QueryRow("PRAGMA user_version").Scan(&version); err != nil || version != 11 {
				t.Fatalf("schema %d: %v", version, err)
			}
			checkDesktopReads(t, db)
		})
	}
}

func checkDesktopReads(t *testing.T, db *cache.DB) {
	t.Helper()
	ctx := t.Context()
	song, err := db.GetSong(ctx, "id")
	if err != nil || song == nil || song.FilePath == nil || *song.FilePath != "media/song" {
		t.Fatalf("song: %+v %v", song, err)
	}
	lyrics, err := db.GetLyrics(ctx, "id")
	if err != nil || lyrics == nil || lyrics.LRC != "line" {
		t.Fatalf("lyrics: %+v %v", lyrics, err)
	}
	stems, err := db.GetStems(ctx, "id")
	if err != nil || stems == nil || stems.AccompPath != "stems/id/music" {
		t.Fatalf("stems: %+v %v", stems, err)
	}
}
