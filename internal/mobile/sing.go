package mobile

import (
	"runtime"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/thedavidweng/openkara/internal/model"
	"github.com/thedavidweng/openkara/internal/ui/stage"
	"github.com/thedavidweng/openkara/internal/ui/uikit"
)

// singSide is what a phone leaves at the sides of the lyrics and the controls.
const singSide = 24

// idle reports that no song is loaded. Between songs the two differ: what shows
// stays, with a finger on it.
func (a *App) idle() bool {
	return a.store.CurrentSong.Get() == nil || a.store.Playback.Get().SongID == nil
}

// shown is the song that plays, or the one on its way.
func (a *App) shown() *model.Song {
	if song := a.playing(); song != nil {
		return song
	}
	return a.opening.Get()
}

func (a *App) playingTitle() string {
	if song := a.shown(); song != nil {
		return a.title(song)
	}
	return ""
}

func (a *App) playingArtist() string {
	if song := a.shown(); song != nil {
		return a.artist(song)
	}
	return ""
}

func (a *App) startOverButton(size float32) {
	iconButton(a.label("mobile.startOver"), size, func() { icon(uikit.IconPrevious, 28, inkColor) }).OnClick(func() { a.store.Seek(0) })
}

func (a *App) nextButton(size float32) {
	iconButton(a.label("player.next"), size, func() { icon(uikit.IconNext, 28, inkColor) }).OnClick(func() { a.store.ChangeTrack(false) })
}

// singPage is the page of the song that plays, on a phone and in a tablet's
// narrow window. It has a bar of its own instead of the system's.
func (a *App) singPage() {
	useColors()
	top := func() float32 { return 0 }
	if a.tablet {
		top = a.belowControls()
	}
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(pageColor), style.PaddingTop(top)).Children(func() {
		if runtime.GOOS != "android" { // MyGo always shows Android's bar.
			a.singBar()
		}
		ui.Show(a.idle, func() {
			ui.Box().Style(style.Grow(1), style.Align(style.Center), style.Justify(style.Center), style.Position(style.Relative)).Children(func() {
				a.nothingPlaying()
				a.singToasts(12)
			})
		}, a.singBody)
	})
}

// nothingPlaying says so, unless a song is on its way.
func (a *App) nothingPlaying() {
	ui.Show(func() bool { return a.opening.Get() == nil }, func() {
		ui.Text(a.label("phone.nothingPlaying")).Style(style.FontSize(17), style.TextColor(dimColor))
	}, func() {
		ui.Spinner().Label(a.label("player.loading")).Style(style.Size(style.Px(28), style.Px(28)), style.TextColor(dimColor))
	})
}

func (a *App) singBar() {
	ui.Row().Style(style.Width(style.Fill), style.Height(touch), style.PaddingX(12), style.Align(style.Center), style.NoShrink(true)).Children(func() {
		iconButton(a.label("common.close"), touch, func() { icon(uikit.IconChevronDown, 26, inkColor) }).OnClick(a.host.closeLyrics)
		ui.Column().Style(style.Grow(1), style.Basis(style.Px(0)), style.MinWidth(0), style.Gap(1)).Children(func() {
			line := func(text func() string, attrs ...style.Attr) {
				ui.Text(text).Style(style.Width(style.Fill), style.SingleLine(true), style.TextAlign(style.Center)).Style(attrs...)
			}
			ui.Show(func() bool { return !a.idle() || a.opening.Get() != nil }, func() {
				line(a.playingTitle, style.FontSize(16), style.FontWeight(style.Semibold), style.TextColor(inkColor))
				line(a.playingArtist, style.FontSize(13), style.TextColor(dimColor))
			})
		})
		ui.Box().Style(style.Width(touch), style.NoShrink(true)) // Keeps the title in the middle.
	})
}

// singToasts lie at the bottom of the lyrics, which end above the controls or
// the sound panel, or of the page while no song is loaded.
func (a *App) singToasts(side float32) {
	a.toasts(func() style.Attr { return style.Of(style.Left(side), style.Right(side), style.Bottom(8)) })
}

func (a *App) singBody() {
	safe := ui.Current().SafeArea()
	sound := ui.NewSignal(false)
	panel, below := ui.NewSignal(float32(0)), ui.NewSignal(float32(0))
	ui.Box().Style(
		style.Grow(1), style.Basis(style.Px(0)), style.MinHeight(0), style.MarginX(singSide-stageMargin), style.Position(style.Relative), style.Overflow(style.Clip),
	).Children(func() {
		// The shared lyrics say some things once, as they are made.
		ui.DynamicOn(a.store.Locale.Get, func(string) { stage.PlaybackStage(a.store, nil) })
		fade(pageFadeDown, style.Top(0), style.Height(24))
		fade(pageFadeUp, style.Bottom(0), style.Height(24))
		a.singToasts(12 + stageMargin - singSide)
	})
	// The lyrics end above the sound panel, which lies over the controls.
	ui.Box().Style(style.NoShrink(true), style.Height(func() float32 {
		return pick(sound.Get(), max(panel.Get()-safe.Get().Bottom-below.Get(), 0), 0)
	}))
	controls := ui.Column().Style(
		style.Width(style.Fill), style.PaddingX(singSide), style.Gap(14), style.NoShrink(true),
		style.PaddingBottom(func() float32 { return max(16-safe.Get().Bottom, 4) }),
	).Children(func() {
		a.seekBar(true)
		ui.Row().Role(ui.RoleGroup).Label(a.label("a11y.playbackControls")).Style(style.Width(style.Fill), style.Align(style.Center), style.Justify(style.SpaceBetween)).Children(func() {
			button := a.soundButton(52, style.Background(fieldColor))
			button.Expanded(sound).OnClick(func() {
				button.Focus(ui.FocusOptions{NoRing: true}) // It gets the focus back.
				sound.Set(true)
			})
			a.startOverButton(52)
			a.playButton(76, 32, onInkColor, style.Background(inkColor))
			a.nextButton(52)
			ui.Box().Style(style.Width(52), style.NoShrink(true))
		})
	})
	size := controls.Size()
	ui.Watch(func() float32 { return size.Get().Height }, func(height, _ float32) { below.Set(height) })
	a.soundSheet(sound, panel)
}

// soundSheet is the sound panel at the bottom of a phone, whose height it tells.
// Nothing dims the lyrics behind it.
func (a *App) soundSheet(open *ui.Signal[bool], height *ui.Signal[float32]) {
	window, safe := ui.Current().Size(), ui.Current().SafeArea()
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Style(style.Justify(style.End), style.Align(style.Stretch))
		size, offset := panel.Size(), ui.NewSignal(ui.Point{})
		ui.Watch(func() float32 { return size.Get().Height }, func(now, _ float32) { height.Set(now) })
		panel.Label(a.label("mobile.sound")).Style(
			style.NoShrink(true), style.MaxHeight(func() float32 { return window.Get().Height - safe.Get().Top - touch }),
			style.PaddingTop(10), style.PaddingX(singSide), style.PaddingBottom(func() float32 { return safe.Get().Bottom + 8 }), style.Gap(18),
			style.Radius(32, 32, 0, 0), style.Background(panelColor), style.BorderWidth(1, 0, 0, 0), style.BorderColor(barEdge),
			style.Shadow(style.BoxShadow{Y: -4, Blur: 24, Color: style.RGBA(0, 0, 0, 0.12)}),
			ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond}, Pose: true}),
			style.Enter(style.TranslatePercent(0, 100)), style.Exit(style.TranslatePercent(0, 100)),
		).Draggable(offset, ui.DraggableOptions{
			Axis: style.Vertical, Bounds: &ui.Rect{H: 2000}, Rigid: true,
			Snap: func(to ui.Point) ui.Point {
				full := size.Get().Height
				return ui.Point{Y: pick(to.Y > full/3, full, 0)}
			},
			OnDragEnd: func(ui.Point) {
				if offset.Peek().Y > 0 {
					open.Set(false)
				}
			},
		})
		ui.Box().Style(style.Size(style.Px(38), style.Px(5)), style.Radius(2.5), style.Background(grabberColor), style.AlignSelf(style.Center), style.NoShrink(true))
		ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(12), style.NoShrink(true)).Children(func() {
			a.soundTitle()
			ui.ButtonBase().Label(a.label("phone.done")).Style(
				style.Height(touch), style.PaddingX(18), style.Radius(touch/2), style.Background(chosenColor), style.Pressed(style.Opacity(0.7)),
			).OnClick(func() { open.Set(false) }).Children(func() {
				ui.Text(a.label("phone.done")).Style(style.FontSize(16), style.FontWeight(style.Semibold), style.TextColor(inkColor), style.SingleLine(true))
			})
		})
		ui.ScrollView().Style(style.MinHeight(0), style.Width(style.Fill), style.Gap(18)).Children(a.soundBody)
	})
}
