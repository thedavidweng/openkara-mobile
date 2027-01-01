package drive

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/thedavidweng/openkara/internal/cache"
	"github.com/thedavidweng/openkara/internal/library"
)

func fixture(t *testing.T, handle http.HandlerFunc) *Client {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.Header.Get("Authorization") != "Bearer fake" {
			t.Error("unexpected request")
			w.WriteHeader(403)
			return
		}
		handle(w, r)
	}))
	t.Cleanup(server.Close)
	c := New(func(context.Context) (string, error) { return "fake", nil })
	c.base = server.URL + "/files"
	return c
}

func TestFolders(t *testing.T) {
	c := fixture(t, func(w http.ResponseWriter, r *http.Request) {
		v := r.URL.Query()
		q := v.Get("q")
		if !strings.Contains(q, "'root' in parents") || !strings.Contains(q, "trashed = false") {
			t.Error(q)
		}
		id, next := "B", "opaque+/="
		if v.Get("pageToken") == next {
			id, next = "A", ""
		}
		if err := json.NewEncoder(w).Encode(map[string]any{"nextPageToken": next, "files": []map[string]string{{"id": id, "name": "Twins", "mimeType": folderMIME}}}); err != nil {
			t.Error(err)
		}
	})
	got, err := c.Folders(t.Context(), "")
	if err != nil || len(got) != 2 || got[0] != (Folder{"A", "Twins"}) || got[1].ID != "B" {
		t.Fatal(got, err)
	}
}

// A shared library usually reaches the user's Drive as a shortcut. The
// listing follows it so the folder and the files inside it are found.
func TestFoldersFollowShortcuts(t *testing.T) {
	c := fixture(t, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		if strings.Contains(q, "'target' in parents") {
			if err := json.NewEncoder(w).Encode(map[string]any{"files": []map[string]any{{"id": "file", "name": "openkara.db", "mimeType": "application/octet-stream"}}}); err != nil {
				t.Error(err)
			}
			return
		}
		if !strings.Contains(q, shortcutMIME) {
			t.Error("the listing does not ask for shortcuts:", q)
		}
		if err := json.NewEncoder(w).Encode(map[string]any{"files": []map[string]any{
			{"id": "shortcut", "name": "openkara", "mimeType": shortcutMIME, "shortcutDetails": map[string]any{"targetId": "target", "targetMimeType": folderMIME}},
			{"id": "doc", "name": "notes", "mimeType": shortcutMIME, "shortcutDetails": map[string]any{"targetId": "sheet", "targetMimeType": "application/vnd.google-apps.spreadsheet"}},
		}}); err != nil {
			t.Error(err)
		}
	})
	got, err := c.Folders(t.Context(), "")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].ID != "target" || got[0].Name != "openkara" {
		t.Fatalf("the shortcut was not followed: %v", got)
	}
	files, err := c.list(t.Context(), got[0].ID, "", false)
	if err != nil || len(files) != 1 || files[0].Name != "openkara.db" {
		t.Fatalf("the target folder was not browsed: %v %v", files, err)
	}
}

func desktop(t *testing.T) []byte {
	path := filepath.Join(t.TempDir(), snapshot)
	db, err := cache.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`INSERT INTO songs(hash,file_path,imported_at) VALUES ('id','media/song',1),('other','media/other',2);
 INSERT INTO lyrics(song_hash,lrc,source,fetched_at) VALUES('id','line','local',1);
 INSERT INTO stems(song_hash,vocals_path,accomp_path,separated_at) VALUES ('id','stems/id/voice','stems/id/music',1)`)
	if err != nil {
		t.Fatal(err)
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestDesktop(t *testing.T) {
	data := desktop(t)
	type item struct{ parent, name, id, body string }
	files := []item{{"selected", snapshot, "db", string(data)}, {"selected", "media", "m", ""}, {"selected", "stems", "s", ""}, {"s", "id", "nested", ""}, {"nested", "voice", "v", "singer"}, {"nested", "music", "a", "backing"}, {"m", "song", "audio", "original"}}
	c := fixture(t, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		for _, f := range files {
			if r.URL.Path == "/files" && strings.Contains(q, quote(f.parent)+" in parents") && strings.Contains(q, "name = "+quote(f.name)) {
				mime := "application/octet-stream"
				if f.body == "" {
					mime = folderMIME
				}
				if err := json.NewEncoder(w).Encode(map[string]any{"files": []map[string]string{{"id": f.id, "name": f.name, "mimeType": mime}}}); err != nil {
					t.Error(err)
				}
				return
			}
			if r.URL.Path == "/files/"+f.id && r.URL.Query().Get("alt") == "media" {
				if _, err := io.WriteString(w, f.body); err != nil {
					t.Error(err)
				}
				return
			}
		}
		t.Error("unexpected request", q)
		w.WriteHeader(404)
	})
	ctx := t.Context()
	dir := t.TempDir()
	if err := c.Open(ctx, "selected", dir); err != nil {
		t.Fatal(err)
	}
	root, err := library.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	db, err := cache.Open(root.DBPath())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	lyrics, err := db.GetLyrics(ctx, "id")
	if err != nil || lyrics == nil || lyrics.LRC != "line" {
		t.Fatal(lyrics, err)
	}
	if _, err := os.Stat(root.Resolve("media/song")); !os.IsNotExist(err) {
		t.Fatal("eager audio")
	}
	if err := c.Prepare(ctx, "selected", dir, "id"); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]string{"media/song": "original", "stems/id/voice": "singer", "stems/id/music": "backing"} {
		b, err := os.ReadFile(root.Resolve(path))
		if err != nil || string(b) != want {
			t.Fatal(path, err)
		}
	}
	if _, err := db.Exec(`UPDATE songs SET file_path='media/../../outside' WHERE hash='id'`); err != nil {
		t.Fatal(err)
	}
	if err := c.Prepare(ctx, "selected", dir, "id"); err != ErrNotLibrary {
		t.Fatal(err)
	}
}

func TestErrors(t *testing.T) {
	for status, want := range map[int]error{403: ErrForbidden, 401: ErrForbidden, 503: ErrOffline, 404: ErrMissing} {
		c := fixture(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(status) })
		if _, err := c.Folders(t.Context(), ""); err != want {
			t.Fatal(status, err)
		}
	}
	sentinel := errors.New("token unavailable")
	c := New(func(context.Context) (string, error) { return "", sentinel })
	if _, err := c.Folders(t.Context(), ""); err != sentinel {
		t.Fatal(err)
	}
	c = fixture(t, func(w http.ResponseWriter, r *http.Request) {
		if _, err := io.WriteString(w, `{"files":[{"id":"one","name":"openkara.db"},{"id":"two","name":"openkara.db"}]}`); err != nil {
			t.Error(err)
		}
	})
	if err := c.Open(t.Context(), "selected", t.TempDir()); err != ErrNotLibrary {
		t.Fatal(err)
	}
	if err := c.get(t.Context(), "", 5, io.Discard); err != errLimit {
		t.Fatal(err)
	}
}
