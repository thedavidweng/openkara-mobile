package drive

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

var ErrChanged = errors.New("Drive database selection changed")

type driveFile struct {
	ID, Name, MimeType, Version string
	ModifiedTime                time.Time
}

type Candidate struct {
	ID, Dir       string
	Modified      time.Time
	Count         int
	Unique        []string // Examples only when Partial is true.
	Err           error
	Partial, Same bool
	titles        map[string]string
	files         []driveFile
}

// Account returns the stable permission ID, not the user's email or token.
func (c *Client) Account(ctx context.Context) (string, error) {
	about := *c
	about.base = strings.TrimSuffix(c.base, "/files") + "/about"
	var body bytes.Buffer
	if err := about.get(ctx, "?fields=user(permissionId)", 64<<10, &body); err != nil {
		return "", err
	}
	var data struct{ User struct{ PermissionID string } }
	if json.Unmarshal(body.Bytes(), &data) != nil || data.User.PermissionID == "" {
		return "", ErrForbidden
	}
	return data.User.PermissionID, nil
}

func (c *Client) snapshots(ctx context.Context, folderID string) ([]driveFile, error) {
	files, err := c.list(ctx, folderID, snapshot, false)
	slices.SortFunc(files, func(a, b driveFile) int { return strings.Compare(a.ID, b.ID) })
	return files, err
}

// CompareAll prepares even a lone candidate separately. The caller owns dir
// and must verify its choice before activating any prepared library.
func (c *Client) CompareAll(ctx context.Context, folderID, dir string) ([]Candidate, error) {
	files, err := c.snapshots(ctx, folderID)
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, ErrNoDatabase
	}
	if err = os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	candidates := make([]Candidate, len(files))
	for i := range files {
		candidates[i] = c.copyCandidate(ctx, folderID, dir, files, i)
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
	}
	compareTitles(candidates)
	return candidates, nil
}

func (c *Client) copyCandidate(ctx context.Context, folderID, dir string, files []driveFile, index int) Candidate {
	f := files[index]
	item := Candidate{ID: f.ID, Modified: f.ModifiedTime, files: files}
	item.Dir, item.Err = os.MkdirTemp(dir, "candidate-")
	if item.Err != nil {
		return item
	}
	pinned := *c
	pinned.snapshotID = f.ID
	item.Err = pinned.Open(ctx, folderID, item.Dir)
	if item.Err == nil {
		item.titles, item.Err = readTitles(ctx, item.Dir)
	}
	item.Count = len(item.titles)
	return item
}

// RetryCopy reuses the other immutable song lists, but only if still current.
func (c *Client) RetryCopy(ctx context.Context, folderID, root string, items []Candidate, index int) ([]Candidate, error) {
	if index < 0 || index >= len(items) || items[index].Err == nil {
		return nil, ErrChanged
	}
	files, err := c.snapshots(ctx, folderID)
	if err != nil {
		return nil, err
	}
	if len(files) != len(items) {
		return nil, ErrChanged
	}
	for i, f := range files {
		if items[i].ID != f.ID || len(items[i].files) != len(files) || i != index && !f.sameRevision(items[i].files[i]) {
			return nil, ErrChanged
		}
	}
	out := slices.Clone(items)
	out[index] = c.copyCandidate(ctx, folderID, root, files, index)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	for i := range out {
		out[i].files = files
	}
	compareTitles(out)
	return out, nil
}

func (f driveFile) sameRevision(old driveFile) bool {
	return f.ID == old.ID && f.Version == old.Version && f.ModifiedTime.Equal(old.ModifiedTime) && (f.Version != "" || !f.ModifiedTime.IsZero())
}

func compareTitles(items []Candidate) {
	counts := map[string]int{}
	partial := false
	for _, item := range items {
		partial = partial || item.Err != nil
		for hash := range item.titles {
			counts[hash]++
		}
	}
	same := !partial && len(items) > 1
	for _, n := range counts {
		if n != len(items) {
			same = false
			break
		}
	}
	for i := range items {
		item := &items[i]
		item.Partial = partial
		item.Same = same
		item.Unique = nil
		for hash, title := range item.titles {
			if partial || counts[hash] == 1 {
				item.Unique = append(item.Unique, title)
			}
		}
		slices.Sort(item.Unique)
	}
}

func readTitles(ctx context.Context, dir string) (map[string]string, error) {
	db, err := database(filepath.Join(dir, snapshot), "ro")
	if err != nil {
		return nil, err
	}
	defer db.Close()
	songs, err := db.ListSongTitleArtists(ctx)
	if err != nil {
		return nil, ErrUnreadable
	}
	titles := make(map[string]string, len(songs))
	for _, song := range songs {
		title := song.Hash
		if song.Title != nil && *song.Title != "" {
			title = *song.Title
		}
		if song.Artist != nil && *song.Artist != "" {
			title += " — " + *song.Artist
		}
		titles[song.Hash] = title
	}
	return titles, nil
}

func (c *Client) VerifyChoice(ctx context.Context, folderID string, candidate Candidate) error {
	if candidate.Err != nil {
		return candidate.Err
	}
	files, err := c.snapshots(ctx, folderID)
	if err != nil {
		return err
	}
	if len(files) != len(candidate.files) {
		return ErrChanged
	}
	found := false
	for i, f := range files {
		old := candidate.files[i]
		if f.ID != old.ID || f.Version != old.Version || !f.ModifiedTime.Equal(old.ModifiedTime) {
			return ErrChanged
		}
		if f.ID == candidate.ID {
			found = f.sameRevision(old)
		}
	}
	if !found {
		return ErrChanged
	}
	return nil
}
