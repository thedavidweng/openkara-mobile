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

	libcompare "github.com/thedavidweng/openkara/internal/snapshot"
)

var ErrChanged = errors.New("drive database selection changed")

type driveFile struct {
	ID, Name, MimeType, Version string
	ModifiedTime                time.Time
	// TargetID and TargetMimeType describe a Drive shortcut.
	TargetID, TargetMimeType string
	// ShortcutDetails is the raw shortcut payload.
	ShortcutDetails struct {
		TargetID       string `json:"targetId"`
		TargetMimeType string `json:"targetMimeType"`
	} `json:"shortcutDetails"`
}

// Candidate is one same-name library copy offered for selection.
//
// The comparison rules live in the shared snapshot package so the desktop app
// and the mobile app describe a copy in exactly the same way.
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
	if err := os.MkdirAll(dir, 0o700); err != nil {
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
	for i := range files {
		f := &files[i]
		if items[i].ID != f.ID || len(items[i].files) != len(files) || i != index && !f.sameRevision(&items[i].files[i]) {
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

func (f *driveFile) sameRevision(old *driveFile) bool {
	return f.ID == old.ID && f.Version == old.Version && f.ModifiedTime.Equal(old.ModifiedTime) && (f.Version != "" || !f.ModifiedTime.IsZero())
}

// compareTitles marks which songs only one copy has.
//
// The shared snapshot package owns these rules; the mobile app only maps the
// outcome onto its own candidate type.
func compareTitles(items []Candidate) {
	shared := make([]libcompare.Candidate, len(items))
	songs := make([]libcompare.SongSet, len(items))
	partial := false
	for i := range items {
		item := &items[i]
		shared[i] = libcompare.Candidate{ID: item.ID, Count: item.Count}
		if item.Err != nil {
			partial = true
			continue
		}
		songs[i] = libcompare.SongSet(item.titles)
	}
	libcompare.MarkUnique(shared, songs, partial)
	for i := range items {
		items[i].Unique = shared[i].Unique
		items[i].Partial = shared[i].Partial
		items[i].Same = shared[i].Same
	}
}

// readTitles lists the songs of one copy by their stable hash.
func readTitles(ctx context.Context, dir string) (map[string]string, error) {
	titles, err := libcompare.ReadTitles(ctx, filepath.Join(dir, snapshot))
	if err != nil {
		return nil, ErrUnreadable
	}
	return titles, nil
}

// VerifyChoice reports whether the chosen copy is still the copy that was
// compared. It fails when the folder gained or lost copies, when a copy was
// replaced by a new version, or when the chosen copy itself is gone.
func (c *Client) VerifyChoice(ctx context.Context, folderID string, candidate *Candidate) error {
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
	for i := range files {
		f := &files[i]
		old := &candidate.files[i]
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
