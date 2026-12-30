package mobile

import (
	"context"
	"log/slog"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/thedavidweng/openkara/internal/model"
	"github.com/thedavidweng/openkara/internal/ui/state"
	"github.com/thedavidweng/openkara/internal/ui/uikit"
)

type filter int

const (
	allSongs filter = iota
	vocalSongs
	playlists
)

type songList struct {
	query  *ui.Signal[string]
	filter *ui.Signal[filter]
	// playlist is the one shown, if any, while filter is playlists.
	playlist *ui.Signal[string]
	// tracks are the songs of the playlist, nil until they are read.
	tracks *ui.Signal[[]string]
	failed *ui.Signal[bool]
	toast  string
	scroll *ui.ScrollState
}

func newSongList() *songList {
	return &songList{
		query: ui.NewSignal(""), filter: ui.NewSignal(allSongs), playlist: ui.NewSignal(""),
		tracks: ui.NewSignalFunc[[]string](nil, nil), failed: ui.NewSignal(false), scroll: ui.NewScrollState(),
	}
}

func (l *songList) show(f filter) {
	l.filter.Set(f)
	l.playlist.Set("")
	l.scroll.ScrollTo(0, 0)
}

func (l *songList) showPlaylist(store *state.Store, id string) {
	l.show(playlists)
	l.query.Set("") // It searched the playlists' names.
	l.tracks.Set(nil)
	l.playlist.Set(id)
	l.readTracks(store)
}

func (l *songList) dismiss(store *state.Store) {
	if l.toast != "" {
		store.DismissToast(l.toast)
		l.toast = ""
	}
}

type reading struct {
	tracks []model.PlaylistTrack
	err    error
}

func (l *songList) readTracks(store *state.Store) {
	id := l.playlist.Peek()
	if id == "" || store.Services == nil || store.Services.Library == nil {
		return
	}
	l.failed.Set(false)
	l.dismiss(store)
	store.RunValue(store.T("playlist.section"), func(ctx context.Context) (any, error) {
		tracks, err := store.Services.Library.PlaylistSongs(ctx, id)
		return reading{tracks, err}, nil // The store would show the error as it is.
	}, func(value any) {
		read, ok := value.(reading)
		if !ok || l.playlist.Peek() != id {
			return
		}
		if read.err != nil {
			slog.Error("read a playlist", "err", read.err)
			l.failed.Set(true)
			l.dismiss(store)
			l.toast = store.Notify(state.ToastError, store.T("catalog.streaming.loadFailed"), "")
			return
		}
		hashes := make([]string, len(read.tracks))
		for i := range read.tracks {
			hashes[i] = read.tracks[i].SongHash
		}
		l.tracks.Set(hashes)
	})
}

type rowKind int

const (
	headerRow rowKind = iota
	songRow
	playlistRow
	stateRow
	footerRow
)

// row is a row of a songList: the header is the first of every list, so that a
// song keeps its place in all layouts.
type row struct {
	kind     rowKind
	key      string
	song     *model.Song
	playlist *model.Playlist
}

func (l *songList) rows(store *state.Store) []row {
	list := []row{{kind: headerRow, key: "header"}}
	query := strings.ToLower(strings.TrimSpace(l.query.Get()))
	if l.filter.Get() == playlists && l.playlist.Get() == "" {
		for _, p := range store.Playlists.Get() {
			if strings.Contains(strings.ToLower(p.Name), query) {
				list = append(list, row{kind: playlistRow, key: "playlist " + p.ID, playlist: &p})
			}
		}
	} else {
		for _, song := range l.songs(store, query) {
			list = append(list, row{kind: songRow, key: "song " + song.Hash, song: song})
		}
	}
	if len(list) == 1 {
		list = append(list, row{kind: stateRow, key: "state"})
	}
	return append(list, row{kind: footerRow, key: "footer"})
}

func (l *songList) songs(store *state.Store, query string) []*model.Song {
	all := store.Songs.Get()
	var found []*model.Song
	add := func(song *model.Song) {
		if matches(song, query) {
			found = append(found, song)
		}
	}
	switch l.filter.Get() {
	case playlists:
		songs := make(map[string]*model.Song, len(all))
		for i := range all {
			songs[all[i].Hash] = &all[i]
		}
		for _, hash := range l.tracks.Get() {
			if song, ok := songs[hash]; ok {
				add(song)
			}
		}
	case vocalSongs:
		separated := store.SeparationProgress.Get()
		for i := range all {
			if len(stemsOf(separated[all[i].Hash])) > 0 {
				add(&all[i])
			}
		}
	default:
		for i := range all {
			add(&all[i])
		}
	}
	return found
}

func matches(song *model.Song, query string) bool {
	return query == "" || strings.Contains(strings.ToLower(text(song.Title, "")), query) ||
		strings.Contains(strings.ToLower(text(song.Artist, "")), query)
}

// stemsOf returns the colors of the stems a song has: vocals and all the rest,
// or vocals, drums, bass and the rest.
func stemsOf(status model.SeparationStatus) []style.Color { //nolint:gocritic // It comes out of a map.
	if status.State != model.SeparationCompleted {
		return nil
	}
	stem, paths := uikit.AdaptiveTheme().Stem, status.StemPaths
	if paths.Drums != nil || paths.Bass != nil || paths.Other != nil {
		return []style.Color{stem.Vocals, stem.Drums, stem.Bass, stem.Instruments}
	}
	return []style.Color{stem.Vocals, stem.Instruments}
}
