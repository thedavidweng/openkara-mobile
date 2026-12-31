// Package mobile holds the screens of OpenKara for phones and tablets.
package mobile

import (
	"github.com/egoist/mygo/ui"

	"github.com/thedavidweng/openkara/internal/config"
	"github.com/thedavidweng/openkara/internal/model"
	"github.com/thedavidweng/openkara/internal/ui/state"
)

type section int

const (
	librarySection section = iota
	onlineSection
	roomSection
)

// App is what the screens share. It lives outside them, so that nothing is lost
// as a tablet's window changes its layout.
type App struct {
	store      *state.Store
	tablet     bool
	library    *songList
	section    *ui.Signal[section]
	settings   *ui.Signal[bool]
	textDetail *ui.Signal[bool]
	host       host
	imp        *imports
	drive      *driveUI
	// opening is the song being loaded after a tap.
	opening *ui.Signal[*model.Song]
	// lyricsAside is set while the landscape lyrics panel is open, so the list can make room.
	lyricsAside *ui.Signal[bool]

	levels wishes[model.StemLevels]
	pitch  wishes[int8]
	tempo  wishes[float32]
	// unmuted holds the levels of the muted stems from before, by stem.
	unmuted map[string]float32
}

type host interface {
	openLyrics()
	closeLyrics()
	openSettings()
	openPlaylist(playlist model.Playlist)
	setAppearance(preference config.ThemePreference)
	setLanguage(code string)
	version() string
	screen() (width, height float32)
}

func newApp(store *state.Store, tablet bool, h host) *App {
	a := &App{
		store: store, tablet: tablet, host: h, library: newSongList(),
		section: ui.NewSignal(librarySection), settings: ui.NewSignal(false), textDetail: ui.NewSignal(false), opening: ui.NewSignal[*model.Song](nil), lyricsAside: ui.NewSignal(false), unmuted: map[string]float32{},
	}
	a.imp = newImports(a)
	a.drive = newDrive(a)
	return a
}

func text(value *string, fallback string) string {
	if value == nil || *value == "" {
		return fallback
	}
	return *value
}

func (a *App) title(song *model.Song) string {
	return text(song.Title, a.text("common.unknownTitle"))
}

func (a *App) artist(song *model.Song) string {
	return text(song.Artist, a.text("common.unknownArtist"))
}
