package drive

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
)

func TestCompareAllRetryAndVerify(t *testing.T) {
	data := desktop(t)
	path := filepath.Join(t.TempDir(), snapshot)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	db, err := database(path, "rw")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`UPDATE songs SET hash='different',title='Moon',artist='Sky' WHERE hash='other'`); err != nil {
		t.Fatal(err)
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	second, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var downloadsA, downloadsB, version, size atomic.Int32
	size.Store(2)
	c := fixture(t, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch r.URL.Path {
		case "/about":
			if q.Get("fields") != "user(permissionId)" {
				t.Error(q)
			}
			fmt.Fprint(w, `{"user":{"permissionId":"account"}}`)
		case "/files":
			if !strings.Contains(q.Get("q"), "'parent' in parents") || !strings.Contains(q.Get("q"), "name = 'openkara.db'") || !strings.Contains(q.Get("fields"), "modifiedTime") {
				t.Error(q)
			}
			files := []map[string]string{{"name": "openkara.db.bak", "id": "ignore"}}
			next := ""
			if size.Load() == 2 && q.Get("pageToken") == "" {
				next = "more"
				files = append(files, map[string]string{"name": snapshot, "id": "b", "version": "1"})
			} else if size.Load() > 0 {
				files = append(files, map[string]string{"name": snapshot, "id": "a", "version": fmt.Sprint(version.Load()), "modifiedTime": "2025-01-01T00:00:00Z"})
			}
			if err := json.NewEncoder(w).Encode(map[string]any{"files": files, "nextPageToken": next}); err != nil {
				t.Error(err)
			}
		case "/files/a":
			downloadsA.Add(1)
			if _, err := w.Write(data); err != nil {
				t.Error(err)
			}
		case "/files/b":
			if downloadsB.Add(1) == 1 {
				w.WriteHeader(403)
				return
			}
			if _, err := w.Write(second); err != nil {
				t.Error(err)
			}
		default:
			t.Error(r.URL.Path)
			w.WriteHeader(404)
		}
	})
	ctx := t.Context()
	root := t.TempDir()
	if id, err := c.Account(ctx); id != "account" || err != nil {
		t.Fatal(id, err)
	}
	items, err := c.CompareAll(ctx, "parent", root)
	// While one copy cannot be read, no unique song list is published: the
	// answer would be wrong. The readable copy stays selectable.
	if err != nil || len(items) != 2 || items[0].ID != "a" || items[0].Modified.IsZero() || items[0].Count != 2 || !items[0].Partial || len(items[0].Unique) != 0 || items[1].Err != ErrForbidden {
		t.Fatal(items, err)
	}
	version.Store(1)
	if _, err = c.RetryCopy(ctx, "parent", root, items, 1); err != ErrChanged {
		t.Fatal(err)
	}
	version.Store(0)
	got, err := c.RetryCopy(ctx, "parent", root, items, 1)
	if err != nil || downloadsA.Load() != 1 || downloadsB.Load() != 2 || items[1].Err == nil || got[1].Partial || got[1].Same || !slices.Equal(got[1].Unique, []string{"Moon — Sky"}) || !slices.Equal(got[0].Unique, []string{"other"}) {
		t.Fatal(got, err)
	}
	if err = c.VerifyChoice(ctx, "parent", &got[0]); err != nil {
		t.Fatal(err)
	}
	version.Store(1)
	if err = c.VerifyChoice(ctx, "parent", &got[0]); err != ErrChanged {
		t.Fatal(err)
	}
	version.Store(0)
	size.Store(1)
	if err = c.VerifyChoice(ctx, "parent", &got[0]); err != ErrChanged {
		t.Fatal(err)
	}
	single, err := c.CompareAll(ctx, "parent", root)
	if err != nil || len(single) != 1 || single[0].Err != nil {
		t.Fatal(single, err)
	}
	size.Store(2)
	if err = c.VerifyChoice(ctx, "parent", &single[0]); err != ErrChanged {
		t.Fatal(err)
	}
	size.Store(0)
	if _, err = c.CompareAll(ctx, "parent", root); err != ErrNoDatabase {
		t.Fatal(err)
	}
}

func TestSameHashesNotTitles(t *testing.T) {
	items := []Candidate{{titles: map[string]string{"a": "one"}}, {titles: map[string]string{"a": "two"}}}
	compareTitles(items)
	if !items[0].Same || !items[1].Same || len(items[0].Unique) != 0 {
		t.Fatal(items)
	}
}

func TestThreeSnapshotsAndSelectedMetadata(t *testing.T) {
	base := desktop(t)
	all := map[string][]byte{}
	for _, id := range []string{"a", "b", "c"} {
		file := filepath.Join(t.TempDir(), snapshot)
		if err := os.WriteFile(file, base, 0o600); err != nil {
			t.Fatal(err)
		}
		db, err := database(file, "rw")
		if err != nil {
			t.Fatal(err)
		}
		for _, q := range []string{"UPDATE songs SET hash=?,title=? WHERE hash='other'", "UPDATE lyrics SET lrc=? WHERE song_hash='id'", "UPDATE stems SET accomp_path='stems/'||?||'/mix' WHERE song_hash='id'"} {
			args := []any{id}
			if strings.Contains(q, "title=") {
				args = append(args, id)
			}
			if _, err = db.Exec(q, args...); err != nil {
				t.Fatal(err)
			}
		}
		if err = db.Close(); err != nil {
			t.Fatal(err)
		}
		all[id], err = os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
	}
	c := fixture(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/files" {
			fmt.Fprint(w, `{"files":[{"id":"c","name":"openkara.db","version":"2"},{"id":"a","name":"openkara.db","version":"4"},{"id":"b","name":"openkara.db","version":"3"}]}`)
			return
		}
		if _, err := w.Write(all[filepath.Base(r.URL.Path)]); err != nil {
			t.Error(err)
		}
	})
	copies, err := c.CompareAll(t.Context(), "folder", t.TempDir())
	if err != nil || len(copies) != 3 {
		t.Fatal(err)
	}
	for i := range copies {
		checkCopy(t, &copies[i], []string{"a", "b", "c"}[i])
	}
}

// checkCopy verifies one prepared copy in its own scope so the database
// handle is closed before the next copy is inspected.
func checkCopy(t *testing.T, v *Candidate, id string) {
	t.Helper()
	if v.Err != nil || v.Count != 2 || !slices.Equal(v.Unique, []string{id}) {
		t.Fatal(id, v.Err)
	}
	db, err := database(filepath.Join(v.Dir, snapshot), "ro")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	l, err := db.GetLyrics(t.Context(), "id")
	if err != nil || l == nil || l.LRC != id {
		t.Fatal("lyrics mismatch", err)
	}
	st, err := db.GetStems(t.Context(), "id")
	if err != nil || st == nil || st.AccompPath != "stems/"+id+"/mix" {
		t.Fatal("stem mismatch", err)
	}
}
