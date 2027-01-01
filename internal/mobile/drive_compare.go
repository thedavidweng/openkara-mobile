package mobile

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/thedavidweng/openkara/mobile/internal/drive"
)

type comparisonReader interface {
	Account(context.Context) (string, error)
	CompareAll(context.Context, string, string) ([]drive.Candidate, error)
	VerifyChoice(context.Context, string, *drive.Candidate) error
}
type copyRecord struct {
	Selected string
	IDs      []string
}
type comparison struct {
	path                   []drive.Folder
	root, record, account  string
	items                  []drive.Candidate
	reader                 comparisonReader
	changed, missing, same bool
	initial                int
}

func (c *comparison) ids() []string {
	ids := make([]string, len(c.items))
	for i := range c.items {
		ids[i] = c.items[i].ID
	}
	slices.Sort(ids)
	return ids
}

func (c *comparison) autoIndex(force bool) int {
	if force {
		return -1
	}
	b, err := os.ReadFile(c.record)
	if os.IsNotExist(err) && len(c.items) == 1 {
		return 0
	}
	if err != nil {
		return -1
	}
	var r copyRecord
	if json.Unmarshal(b, &r) == nil && slices.Equal(r.IDs, c.ids()) {
		for i := range c.items {
			item := &c.items[i]
			if item.ID == r.Selected {
				if item.Err == nil {
					return i
				}
				return -1
			}
		}
	}
	c.missing = r.Selected != "" && !slices.Contains(c.ids(), r.Selected)
	c.changed = true
	return -1
}

func (c *comparison) save(index int) {
	b, _ := json.Marshal(copyRecord{c.items[index].ID, c.ids()})
	if os.MkdirAll(filepath.Dir(c.record), 0o700) != nil {
		return
	}
	tmp := c.record + ".new"
	if os.WriteFile(tmp, b, 0o600) == nil {
		_ = os.Rename(tmp, c.record)
	}
}

func (d *driveUI) compare(ctx context.Context, r comparisonReader, path []drive.Folder, root string, force bool) (*comparison, int, error) {
	id := path[len(path)-1].ID
	account, err := r.Account(ctx)
	if err != nil {
		return nil, -1, err
	}
	if account == "" {
		return nil, -1, drive.ErrForbidden
	}
	items, err := r.CompareAll(ctx, id, root)
	if err != nil {
		return nil, -1, err
	}
	if len(items) == 0 {
		return nil, -1, drive.ErrNoDatabase
	}
	record := filepath.Join(d.bookmark()+".choices", fmt.Sprintf("%x", sha256.Sum256([]byte(account+"\x00"+id))))
	c := &comparison{path: path, root: root, record: record, account: account, reader: r, items: items, initial: -1, same: items[0].Same}
	auto := c.autoIndex(force)
	if len(items) == 1 && items[0].Err != nil {
		return nil, -1, items[0].Err
	}
	return c, auto, nil
}

func (d *driveUI) useCopy(c *comparison, index int) {
	if index < 0 || index >= len(c.items) || c.items[index].Err != nil {
		return
	}
	item := &c.items[index]
	folder := c.path[len(c.path)-1]
	var dest string
	d.run(&drivePage{path: c.path, loading: "opening", retry: func() { d.openMode(c.path, true) }}, func(ctx context.Context) error {
		d.files.Lock()
		defer d.files.Unlock()
		defer os.RemoveAll(c.root)
		account, err := c.reader.Account(ctx)
		if err != nil {
			return err
		}
		if account != c.account {
			return drive.ErrChanged
		}
		if err := c.reader.VerifyChoice(ctx, folder.ID, item); err != nil {
			return err
		}
		if err := snapshotLyrics(ctx, item.Dir); err != nil {
			return err
		}
		dest, err = os.MkdirTemp(driveCache(), "snapshot-")
		if err != nil {
			return err
		}
		if err := os.Remove(dest); err != nil {
			return err
		}
		return os.Rename(item.Dir, dest)
	}, func() { d.activateChoice(folder, dest, func() { c.save(index) }) }, func() {
		if dest != "" {
			go os.RemoveAll(dest)
		}
	})
}

type retryReader interface {
	RetryCopy(context.Context, string, string, []drive.Candidate, int) ([]drive.Candidate, error)
}

func (d *driveUI) retryCopy(c *comparison, index, selected int) {
	reader, ok := c.reader.(retryReader)
	if !ok {
		go os.RemoveAll(c.root)
		d.openMode(c.path, true)
		return
	}
	var items []drive.Candidate
	d.run(&drivePage{path: c.path, loading: "opening", retry: func() { d.openMode(c.path, true) }}, func(ctx context.Context) error {
		d.files.Lock()
		defer d.files.Unlock()
		account, err := c.reader.Account(ctx)
		if err != nil {
			return err
		}
		if account != c.account {
			return drive.ErrChanged
		}
		items, err = reader.RetryCopy(ctx, c.path[len(c.path)-1].ID, c.root, c.items, index)
		if err != nil {
			return err
		}
		if len(items) != len(c.items) {
			return drive.ErrChanged
		}
		for i := range items {
			if items[i].ID != c.items[i].ID {
				return drive.ErrChanged
			}
		}
		return nil
	}, func() {
		c.items = items
		c.initial = selected
		c.same = items[0].Same
		d.show(&drivePage{path: c.path, comparison: c})
	}, func() { go os.RemoveAll(c.root) })
}
