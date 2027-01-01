package mobile

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/dustin/go-humanize"

	"github.com/thedavidweng/openkara/internal/cache"
	"github.com/thedavidweng/openkara/internal/model"
	"github.com/thedavidweng/openkara/internal/ui/state"
	"github.com/thedavidweng/openkara/mobile/internal/drive"
	"github.com/thedavidweng/openkara/mobile/internal/importer"
)

func (m *imports) switchNow() {
	card := m.card.Peek()
	m.switchTo(card.switchID, card.title, card.second)
}

func (m *imports) switchTo(id, toast, detail string) {
	if id == "" || m.importing() {
		return
	}
	fromDrive := m.app.drive.active()
	if fromDrive {
		m.busy.Set(true)
	}
	go func() {
		var err error
		for range 50 {
			err = m.session.Run(m.dataDir(), false, func() error {
				if fromDrive {
					m.app.drive.files.Lock()
					defer m.app.drive.files.Unlock()
				}
				return m.stopAndSelect(id)
			})
			if !errors.Is(err, importer.ErrBusy) {
				break
			}
			time.Sleep(20 * time.Millisecond)
		}
		m.post(func() {
			if fromDrive {
				m.busy.Set(false)
				if err == nil {
					m.app.drive.resetList()
				}
				return
			}
			if err != nil {
				return
			}
			m.app.library.show(allSongs)
			m.app.library.query.Set("")
			m.app.store.RefreshLibrary()
			m.card.Set(cardState{})
			m.switcher.Set(false)
			if toast != "" {
				m.app.store.Notify(state.ToastSuccess, toast, detail)
			}
		})
	}()
}

func (m *imports) stopAndSelect(id string) error {
	ctx := context.Background()
	if audio := m.app.store.Services.Audio; audio != nil {
		_, _ = audio.Stop(ctx)
		audio.Clear()
	}
	_, err := m.app.store.Services.Library.SelectLibrary(ctx, &id)
	if err != nil {
		return err
	}
	m.post(func() {
		m.app.store.Playback.Set(model.PlaybackSnapshot{})
		m.app.store.CurrentSong.Set(nil)
		m.app.opening.Set(nil)
		m.app.store.Lyrics.Set(nil)
		m.app.store.Queue.Set(nil)
		m.app.host.closeLyrics()
	})
	return nil
}

func (m *imports) libraries() []model.RegisteredLibrary {
	status := m.app.store.LibraryStatus.Get()
	libs := status.Registry.Libraries
	if len(libs) == 0 && m.app.store.Services != nil && m.app.store.Services.Config != nil {
		libs = m.app.store.Services.Config.Config().Libraries
	}
	if f := m.app.drive.selected.Get(); f.ID != "" {
		for i := range libs {
			if libs[i].ID == driveID {
				return libs
			}
		}
		return append(libs[:len(libs):len(libs)], model.RegisteredLibrary{ID: driveID, DisplayName: f.Name})
	}
	return libs
}

func (m *imports) activeID() string {
	status := m.app.store.LibraryStatus.Get()
	if status.Registry.ActiveLibraryID != nil {
		return *status.Registry.ActiveLibraryID
	}
	if m.app.store.Services != nil && m.app.store.Services.Config != nil {
		if id := m.app.store.Services.Config.Config().ActiveLibraryID; id != nil {
			return *id
		}
	}
	return ""
}

func (m *imports) defaultLib() *model.RegisteredLibrary {
	libs := m.libraries()
	for i := range libs {
		if filepath.Base(libs[i].RootPath) == "library" {
			lib := libs[i]
			return &lib
		}
	}
	if len(libs) == 0 {
		return nil
	}
	lib := libs[0]
	return &lib
}

func (m *imports) libName(l *model.RegisteredLibrary) string {
	if filepath.Base(l.RootPath) == "library" {
		return m.app.text("mobile.import.defaultLibrary")
	}
	if l.DisplayName != "" {
		return l.DisplayName
	}
	return filepath.Base(l.RootPath)
}

func (m *imports) manyLibraries() bool { return len(m.libraries()) > 1 }

func (m *imports) titleText(playlist string) string {
	if playlist != "" {
		return playlist
	}
	if !m.manyLibraries() {
		return m.app.text("sidebar.library")
	}
	id := m.activeID()
	libs := m.libraries()
	for i := range libs {
		if libs[i].ID == id {
			return m.libName(&libs[i])
		}
	}
	return m.app.text("sidebar.library")
}

func (m *imports) ordered() []model.RegisteredLibrary {
	var first, rest []model.RegisteredLibrary
	libs := m.libraries()
	for i := range libs {
		if filepath.Base(libs[i].RootPath) == "library" {
			first = append(first, libs[i])
			continue
		}
		rest = append(rest, libs[i])
	}
	return append(first, rest...)
}

func (m *imports) songCount(l *model.RegisteredLibrary) int {
	if l.RootPath == "" {
		return 0
	}
	if l.ID == m.activeID() {
		return len(m.app.store.Songs.Get())
	}
	db, err := cache.Open(filepath.Join(l.RootPath, cache.LibraryDatabaseFilename))
	if err != nil {
		return 0
	}
	defer db.Close()
	var n int
	_ = db.QueryRow("SELECT COUNT(*) FROM songs").Scan(&n)
	return n
}

func (m *imports) libSize(l *model.RegisteredLibrary) string {
	var total int64
	_ = filepath.WalkDir(l.RootPath, func(_ string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		info, e := d.Info()
		if e == nil {
			total += info.Size()
		}
		return nil
	})
	return humanize.Bytes(uint64(max(total, 0)))
}

func (m *imports) openSwitch() {
	if m.importing() || !m.manyLibraries() {
		return
	}
	m.choice.Set(false)
	m.switcher.Set(true)
}

func (m *imports) pickLibrary(id string) {
	m.switcher.Set(false)
	if id == m.activeID() {
		return
	}
	if id == driveID {
		f := m.app.drive.selected.Peek()
		m.app.drive.open([]drive.Folder{f})
		return
	}
	m.app.drive.close()
	m.switchTo(id, "", "")
}

func (m *imports) confirmDelete(l *model.RegisteredLibrary) {
	m.switcher.Set(false)
	name := m.libName(l)
	body := fill(m.app.text("mobile.import.deleteBody"), "{{name}}", name, "{{size}}", m.libSize(l))
	if l.ID == m.activeID() {
		target := name
		if def := m.defaultLib(); def != nil {
			target = m.libName(def)
		}
		body += "\n" + fill(m.app.text("mobile.import.deleteActive"), "{{name}}", target)
	}
	go func() {
		btn := m.ask(
			fill(m.app.text("mobile.import.deleteTitle"), "{{name}}", name), body,
			[]string{m.app.text("library.delete"), m.app.text("common.cancel")}, 1, 1,
		)
		m.post(func() {
			if btn == 0 {
				m.deleteLibrary(l)
			}
		})
	}()
}

func (m *imports) deleteLibrary(l *model.RegisteredLibrary) {
	go func() {
		err := m.session.Run(m.dataDir(), false, func() error {
			ctx := context.Background()
			if l.ID == m.activeID() {
				def := m.defaultLib()
				if def == nil {
					return errors.New("no default library")
				}
				if err := m.stopAndSelect(def.ID); err != nil {
					return err
				}
			}
			if _, err := m.app.store.Services.Library.DeleteLibrary(ctx, l.ID, true); err != nil {
				return err
			}
			if filepath.Base(l.RootPath) == "contents" {
				_ = os.RemoveAll(filepath.Dir(l.RootPath))
			}
			return nil
		})
		m.post(func() {
			if err != nil {
				m.app.store.Notify(state.ToastError, m.app.text("mobile.import.deleteFailed"), "")
				return
			}
			m.app.store.RefreshLibrary()
		})
	}()
}
