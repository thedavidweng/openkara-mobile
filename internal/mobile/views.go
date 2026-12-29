// Package mobile holds the screens of OpenKara on phones and tablets.
package mobile

import (
	"context"
	"log/slog"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	widgets "github.com/egoist/mygo/ui/mobile"

	"github.com/thedavidweng/openkara/internal/model"
	"github.com/thedavidweng/openkara/internal/ui/stage"
	"github.com/thedavidweng/openkara/internal/ui/state"
	"github.com/thedavidweng/openkara/internal/ui/uikit"
)

const rowHeight = 60

func text(value *string, fallback string) string {
	if value == nil || *value == "" {
		return fallback
	}
	return *value
}

// LibraryView lists the songs. A tap plays one and calls open with its title.
func LibraryView(store *state.Store, open func(title string)) func() {
	return func() {
		theme := uikit.AdaptiveTheme()
		ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(theme.Surface)).Children(func() {
			ui.Show(func() bool { return len(store.Songs.Get()) == 0 }, func() {
				ui.Text("No songs yet.").Role(ui.RoleStatus).Style(style.Padding(24), style.FontSize(17), style.TextColor(theme.TextDim))
			}, func() {
				ui.List(store.Songs.Get, func(song model.Song) string { return song.Hash }, func(song model.Song, _ ui.ListRow) {
					title := text(song.Title, song.Hash)
					widgets.ListRow(widgets.RowOptions{Title: title, Subtitle: text(song.Artist, "")}).Style(style.Height(rowHeight)).OnClick(func() {
						play(store, song.Hash)
						open(title)
					})
				}).RowHeight(rowHeight).Style(style.Width(style.Fill), style.Height(style.Fill))
			})
		})
	}
}

func play(store *state.Store, song string) {
	tapped := time.Now()
	store.Run("Play song", func(ctx context.Context) error {
		_, err := store.Services.Audio.Load(ctx, song, 0, true)
		slog.Info("song loaded", "after", time.Since(tapped).Round(time.Millisecond), "err", err)
		return err
	})
}

// SingView shows the lyrics of the song being played above its controls.
func SingView(store *state.Store) func() {
	return func() {
		theme := uikit.AdaptiveTheme()
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(theme.Surface)).Children(func() {
			stage.PlaybackStage(store, nil)
			ui.Column().Style(style.Width(style.Fill), style.Padding(12, 20, 20, 20), style.Gap(12), style.Align(style.Center), style.NoShrink(true)).Children(func() {
				stage.SeekBar(store)
				stage.PlayControls(store)
			})
		})
	}
}
