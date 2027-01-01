package mobile

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"

	"github.com/thedavidweng/openkara/internal/cache"
	"github.com/thedavidweng/openkara/internal/config"
	"github.com/thedavidweng/openkara/internal/model"
	"github.com/thedavidweng/openkara/mobile/internal/drive"
)

const driveID = "mobile-drive"

func removeSnapshot(c *config.AppConfig) {
	c.Libraries = slices.DeleteFunc(c.Libraries, func(l model.RegisteredLibrary) bool { return l.ID == driveID })
	if c.ActiveLibraryID != nil && *c.ActiveLibraryID == driveID {
		c.ActiveLibraryID = nil
		if len(c.Libraries) > 0 {
			id := c.Libraries[0].ID
			c.ActiveLibraryID = &id
		}
	}
}

// ClearDriveCache runs before opening the engine. A snapshot is never durable;
// only the bookmark survives a restart or a container move.
func ClearDriveCache(data string) error {
	cfg, err := config.Open(data)
	if err != nil {
		return err
	}
	if slices.ContainsFunc(cfg.Config().Libraries, func(l model.RegisteredLibrary) bool { return l.ID == driveID }) {
		if err := cfg.Update(removeSnapshot); err != nil {
			return err
		}
	}
	return os.RemoveAll(driveCache())
}

func driveCache() string { return filepath.Join(os.TempDir(), "openkara-drive") }

func (d *driveUI) bookmark() string {
	name := "drive.json"
	if sampleSource != nil {
		name = "drive-sample.json"
	}
	return filepath.Join(d.app.imp.dataDir(), name)
}

func (d *driveUI) restore() {
	var f drive.Folder
	data, err := os.ReadFile(d.bookmark())
	if err == nil && json.Unmarshal(data, &f) == nil {
		d.connected = true
		d.selected.Set(f)
	}
}

func (d *driveUI) remember(f drive.Folder) {
	d.selected.Set(f)
	data, _ := json.Marshal(f)
	_ = os.WriteFile(d.bookmark(), data, 0o600)
}

func (d *driveUI) active() bool { return d.app.imp.activeID() == driveID }

func (d *driveUI) currentDir() string {
	cfg := d.app.store.Services.Config.Config()
	if l := cfg.ActiveLibrary(); l != nil && l.ID == driveID {
		return l.RootPath
	}
	return ""
}

func (d *driveUI) resetList() {
	a := d.app
	a.library.show(allSongs)
	a.library.query.Set("")
	a.imp.card.Set(cardState{})
	a.store.Songs.Set(nil)
	a.store.Playlists.Set(nil)
	a.store.Lyrics.Set(nil)
	status := a.store.LibraryStatus.Peek()
	status.Ready = false
	status.Loading = true
	status.Error = nil
	cfg := a.store.Services.Config.Config()
	status.Registry = model.LibraryRegistrySnapshot{ActiveLibraryID: cfg.ActiveLibraryID, Libraries: cfg.Libraries}
	a.store.LibraryStatus.Set(status)
	a.store.RefreshLibrary()
}

// Only the short registry commit is non-cancellable. Network work always
// finishes in a private directory before touching the playing library.
func (d *driveUI) activate(f drive.Folder, dir string) { d.activateChoice(f, dir, nil) }

func (d *driveUI) activateChoice(f drive.Folder, dir string, remember func()) {
	m := d.app.imp
	d.close()
	m.busy.Set(true)
	go func() {
		cfg := d.app.store.Services.Config
		var old string
		err := m.session.Run(m.dataDir(), false, func() error {
			d.files.Lock()
			defer d.files.Unlock()
			before := cfg.Config()
			for i := range before.Libraries {
				if before.Libraries[i].ID == driveID {
					old = before.Libraries[i].RootPath
				}
			}
			if err := cfg.Update(func(c *config.AppConfig) {
				removeSnapshot(c)
				c.Libraries = append(c.Libraries, model.RegisteredLibrary{ID: driveID, Kind: model.LibraryKindLocal, RootPath: dir, DisplayName: f.Name})
			}); err != nil {
				return err
			}
			if err := m.stopAndSelect(driveID); err != nil {
				_ = cfg.Update(func(c *config.AppConfig) { c.Libraries = before.Libraries; c.ActiveLibraryID = before.ActiveLibraryID })
				return err
			}
			return nil
		})
		if err != nil {
			_ = os.RemoveAll(dir)
		} else if filepath.Dir(old) == driveCache() {
			_ = os.RemoveAll(old)
		}
		m.post(func() {
			m.busy.Set(false)
			if err != nil {
				d.show(&drivePage{problem: driveProblem(err), retry: func() { d.open([]drive.Folder{f}) }})
				return
			}
			d.remember(f)
			if remember != nil {
				remember()
			}
			d.resetList()
		})
	}()
}

func (d *driveUI) confirm() {
	d.app.imp.switcher.Set(false)
	d.close()
	a := d.app
	title, body, cancel := a.text("mobile.drive.disconnect"), a.text("mobile.drive.confirm"), a.text("common.cancel")
	go func() {
		if a.imp.ask(title, body, []string{title, cancel}, 1, 1) == 0 {
			a.imp.post(d.forget)
		}
	}()
}

func (d *driveUI) forget() {
	m := d.app.imp
	m.busy.Set(true)
	wasActive := d.active()
	def := m.defaultLib()
	d.show(&drivePage{loading: "disconnecting"})
	go func() {
		d.files.Lock()
		err := m.session.Run(m.dataDir(), false, func() error {
			if wasActive {
				if def == nil || def.ID == driveID {
					return errors.New("no local library")
				}
				if err := m.stopAndSelect(def.ID); err != nil {
					return err
				}
			}
			if err := d.app.store.Services.Config.Update(removeSnapshot); err != nil {
				return err
			}
			_ = os.RemoveAll(d.bookmark() + ".choices")
			if err := os.Remove(d.bookmark()); err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
			return os.RemoveAll(driveCache())
		})
		d.files.Unlock()
		removed := err == nil
		if removed {
			err = d.disconnect(context.Background())
		}
		m.post(func() {
			m.busy.Set(false)
			d.close()
			if removed {
				d.connected = false
				d.selected.Set(drive.Folder{})
			}
			if wasActive {
				d.resetList()
			} else {
				d.app.store.RefreshLibrary()
			}
			if err != nil {
				d.show(&drivePage{problem: driveProblem(err), retry: d.forget})
			}
		})
	}()
}

// The shared engine normally looks up missing lyrics and upgrades line-timed
// lyrics online. Mark those checks fresh only in the throwaway snapshot so a
// Drive song never needs to send its metadata to a lyrics provider.
func snapshotLyrics(ctx context.Context, dir string) error {
	db, err := cache.Open(filepath.Join(dir, cache.LibraryDatabaseFilename))
	if err != nil {
		return drive.ErrUnreadable
	}
	defer db.Close()
	_, err = db.ExecContext(ctx, `PRAGMA trusted_schema=OFF;
 UPDATE lyrics SET word_timed_checked_at=unixepoch(), fetched_at=CASE WHEN source='absent' THEN unixepoch() ELSE fetched_at END;
 INSERT OR IGNORE INTO lyrics(song_hash,lrc,source,fetched_at) SELECT hash,'','absent',unixepoch() FROM songs;`)
	if err != nil {
		return drive.ErrUnreadable
	}
	return ctx.Err()
}
