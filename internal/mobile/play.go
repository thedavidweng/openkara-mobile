package mobile

import (
	"context"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/thedavidweng/openkara/internal/model"
	"github.com/thedavidweng/openkara/internal/ui/state"
)

func (a *App) play(song *model.Song, lyrics bool) bool {
	if format := playbackBlock(song); format != "" {
		a.store.Notify(state.ToastWarning, fill(a.text("mobile.unsupportedPlaybackFormat"), "{{format}}", format), "")
		return false
	}
	if a.imp.importing() && a.drive.active() {
		return false
	}
	if a.drive.active() {
		a.drive.prepare(song, false, lyrics)
		return false
	}
	return a.playReady(song)
}

func (a *App) playReady(song *model.Song) bool {
	remote := a.drive.active()
	var dir string
	if remote {
		dir = a.drive.currentDir()
	}
	store, tapped := a.store, time.Now()
	a.opening.Set(song)
	store.RunValue("Play song", func(ctx context.Context) (any, error) {
		if remote {
			a.drive.files.Lock()
			defer a.drive.files.Unlock()
			if dir == "" || a.drive.currentDir() != dir {
				return nil, nil
			}
		}
		_, err := store.Services.Audio.Load(ctx, song.Hash, 0, true)
		slog.Info("song loaded", "after", time.Since(tapped).Round(time.Millisecond), "ok", err == nil)
		return err, nil
	}, func(result any) {
		if a.opening.Peek() != song {
			return
		}
		a.opening.Set(nil)
		if err, failed := result.(error); failed {
			if remote {
				store.Notify(state.ToastError, a.drive.text("missing"), "")
				return
			}
			store.ReportError("Play song", err)
		}
	})
	return true
}

// enqueue puts a song in the queue and says so. Unlike the desktop's
// store.PlaySong, it never starts the song.
func (a *App) enqueue(song *model.Song) {
	if a.drive.active() {
		if a.imp.importing() {
			return
		}
		a.drive.prepare(song, true, false)
		return
	}
	a.enqueueReady(song)
}

func (a *App) enqueueReady(song *model.Song) {
	store, title := a.store, a.title(song)
	if store.Services == nil || store.Services.Audio == nil {
		return
	}
	said := "queue.addedToast"
	if slices.ContainsFunc(store.Queue.Peek(), func(item model.QueueItem) bool { return item.SongID == song.Hash }) {
		said = "queue.alreadyQueuedToast"
	}
	store.RunValue(store.T("library.addToQueue"), func(ctx context.Context) (any, error) {
		return store.Services.Audio.Enqueue(ctx, []string{song.Hash}, "")
	}, func(any) {
		store.Notify(state.ToastSuccess, store.T(said, map[string]any{"title": title}), "")
	})
}

// singing returns the line of doc being sung at a time of the song, or "" when
// the lyrics are not the song's or have no times.
func singing(doc *model.LyricsDocument, song string, at int64) string {
	if doc == nil || doc.SongID != song || doc.Timing == model.LyricsTimingPlain {
		return ""
	}
	line := ""
	for i := range doc.Lines {
		if int64(doc.Lines[i].TimeMS) > at {
			break
		}
		if words := strings.TrimSpace(doc.Lines[i].Text); words != "" {
			line = words
		}
	}
	return line
}

func (a *App) secondLine(song *model.Song) string {
	at := int64(a.store.PlaybackPositionMS.Get()) + a.store.LyricsOffsetMs.Get()
	if line := singing(a.store.Lyrics.Get(), song.Hash, at); line != "" {
		return line
	}
	return a.artist(song)
}
