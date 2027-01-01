package mobile

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/thedavidweng/openkara/internal/model"
	"github.com/thedavidweng/openkara/internal/ui/state"
	"github.com/thedavidweng/openkara/internal/ui/uikit"
)

const (
	barHeight  = 60
	tabsHeight = 60
	// keyboardFrom is more than any bar covers at the bottom of a window.
	keyboardFrom = 200
)

// Leave room for both lines of song metadata at larger sizes.
func playbackBarHeight() float32 {
	h := max(barHeight, 12+1.5*(font(16)+font(13)))
	if enlargedText() {
		h += touch
	}
	return h
}

func (a *App) playing() *model.Song {
	song := a.store.CurrentSong.Get()
	if id := a.store.Playback.Get().SongID; song == nil || id == nil || *id != song.Hash {
		return nil
	}
	return song
}

func (a *App) loading() bool { return a.store.Playback.Get().State == model.PlaybackLoading }

// slides brings an element up as it appears; with reduced motion it only fades.
func slides() style.Attr {
	return style.Of(
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond}, Opacity: true, Pose: true}),
		style.Enter(style.Opacity(0), style.Y(12)), style.Exit(style.Opacity(0), style.Y(12)),
	)
}

func (a *App) overlays() {
	safe := ui.Current().SafeArea()
	// UIKit already includes the native tab bar in the phone safe area.
	// Only the narrow tablet draws its own tabs inside the page.
	bottom := float32(8)
	if a.tablet {
		bottom += tabsHeight + tabsMargin
	}
	shown := func() bool { return a.playing() != nil && safe.Get().Bottom < keyboardFrom }
	above := func() float32 { return pick(shown(), bottom+playbackBarHeight()+8, bottom) }
	toasts := a.toasts(func() style.Attr { return style.Of(style.Left(12), style.Right(12), style.Bottom(above())) })
	a.underBars(func() float32 {
		if len(a.store.Toasts.Get()) > 0 {
			return above() + toasts.Size().Get().Height
		}
		return above() - 8
	})
	ui.Show(shown, func() { a.nowPlaying(bottom) })
}

// fade lies over what scrolls under it and leaves it the touches.
func fade(gradient ui.Gradient, place ...style.Attr) {
	ui.Box().PassThrough(true).Style(style.Position(style.Absolute), style.Left(0), style.Right(0), ui.GradientFill(gradient)).Style(place...)
}

// underBars hides the songs behind the bars, which reach up to top.
func (a *App) underBars(top func() float32) {
	safe := ui.Current().SafeArea()
	ui.Box().PassThrough(true).Style(
		style.Position(style.Absolute), style.Left(0), style.Right(0), style.Background(pageColor),
		style.Height(func() float32 { return top() + safe.Get().Bottom }), style.Bottom(func() style.Length { return style.Offset(-safe.Get().Bottom) }),
	)
	fade(pageFadeUp, style.Height(16), style.Bottom(top))
}

func (a *App) nowPlaying(bottom float32) {
	song := func() *model.Song {
		if playing := a.playing(); playing != nil {
			return playing
		}
		return &model.Song{} // It goes, still showing.
	}
	ui.Row().Role(ui.RoleGroup).Label(a.label("a11y.playbackControls")).Style(
		style.Position(style.Absolute), style.Left(12), style.Right(12), style.Bottom(bottom), style.Height(playbackBarHeight),
		style.Radius(20), style.Background(barColor), style.BorderWidth(1), style.BorderColor(barEdge), style.Shadow(barShadow),
		style.Align(style.Center), style.PaddingRight(8), slides(), adaptiveRow(),
	).Children(func() {
		ui.ButtonBase().Label(func() string {
			return a.sentence(a.text("a11y.nowPlaying"), a.title(song()), a.artist(song()))
		}).Description(a.label("player.showLyrics")).Style(
			style.Grow(1), style.MinWidth(0), style.Height(pick(enlargedText(), style.Px(playbackBarHeight()-touch), style.Fill)), style.Align(style.Center), style.Justify(style.Start), style.Gap(12), style.PaddingLeft(7),
			style.Pressed(style.Opacity(0.6)),
		).OnClick(a.host.openLyrics).Children(func() {
			if !enlargedText() {
				a.cover(song, touch, 12)
			}
			names(func() string { return a.title(song()) }, func() string { return a.secondLine(song()) })
		})
		ui.Row().Style(style.Justify(style.End)).Children(func() {
			a.playButton(touch, 22, inkColor)
			iconButton(a.label("player.next"), touch, func() { icon(uikit.IconNext, 22, inkColor) }).OnClick(func() { a.store.ChangeTrack(false) })
		})
	})
}

func (a *App) playButton(size, face float32, color style.Color, attrs ...style.Attr) {
	playing := func() bool { return a.store.Playback.Get().IsPlaying }
	iconButton(func() string {
		if a.loading() {
			return a.text("player.loading")
		}
		return a.text(pick(playing(), "player.pause", "player.play"))
	}, size, func() {
		ui.Show(a.loading, func() {
			ui.Spinner().AccessHidden(true).Style(style.Size(style.Px(face), style.Px(face)), style.TextColor(color))
		}, func() {
			ui.Show(playing, func() { icon(uikit.IconPause, face, color) }, func() { icon(uikit.IconPlay, face, color) })
		})
	}, attrs...).OnClick(a.store.TogglePlayback)
}

// toasts shows what the store has to say. The shared toasts are made for the
// corner of a desktop window.
func (a *App) toasts(place func() style.Attr) ui.Element {
	return ui.Column().Style(style.Position(style.Absolute), style.Gap(8), style.ZIndex(10), style.Dynamic(place)).PassThrough(func() bool {
		return len(a.store.Toasts.Get()) == 0
	}).Children(func() {
		ui.For(a.store.Toasts.Get, func(toast state.ToastNotification) string { return toast.ID }, func(toast state.ToastNotification) { a.toast(&toast) })
	})
}

func (a *App) toast(toast *state.ToastNotification) {
	mark, role := uikit.IconInfo, ui.RoleStatus
	switch toast.Kind {
	case state.ToastSuccess:
		mark = uikit.IconCheck
	case state.ToastError, state.ToastWarning:
		mark, role = uikit.IconWarning, ui.RoleAlert
	}
	ui.Row().Role(role).Label(toast.Title).Style(
		style.Width(style.Fill), style.MinHeight(48), style.Radius(16), style.Background(barColor), style.BorderWidth(1), style.BorderColor(barEdge), style.Shadow(barShadow),
		style.Align(style.Center), style.Gap(10), style.PaddingLeft(14), slides(),
	).Children(func() {
		icon(mark, 18, inkColor)
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(2), style.PaddingY(10)).Children(func() {
			ui.Text(toast.Title).Style(style.FontSize(font(15)), style.FontWeight(style.Medium), style.TextColor(inkColor), style.Wrap(true))
			if toast.Message != "" {
				ui.Text(toast.Message).Style(style.FontSize(font(13)), style.TextColor(dimColor), style.Wrap(true))
			}
		})
		if toast.RetryAction != nil {
			ui.ButtonBase().Label(a.label("common.retry")).Style(style.MinHeight(touch), style.PaddingX(8), style.Align(style.Center), style.NoShrink(true)).OnClick(func() {
				a.store.DismissToast(toast.ID)
				toast.RetryAction()
			}).Children(func() {
				ui.Text(a.label("common.retry")).Style(style.FontSize(font(15)), style.FontWeight(style.Semibold), style.TextColor(inkColor))
			})
		}
		iconButton(a.label("common.close"), touch, func() { icon(uikit.IconClose, 16, dimColor) }).OnClick(func() { a.store.DismissToast(toast.ID) })
	})
}
