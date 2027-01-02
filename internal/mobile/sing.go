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
	panels := newSingPanels()
	ui.Watch(func() bool { return a.idle() && a.opening.Get() == nil }, func(idle, _ bool) {
		if idle {
			panels.lyrics.Set(false)
			panels.sound.Set(false)
		}
	})
	ui.Column().Style(style.PaddingRight(panels.inset), style.Width(style.Fill), style.Height(style.Fill), style.Background(pageColor), style.PaddingTop(top)).Children(func() {
		if runtime.GOOS != "android" { // MyGo always shows Android's bar.
			a.singBar(panels)
		}
		ui.Show(a.idle, func() {
			ui.Box().Style(style.Grow(1), style.Align(style.Center), style.Justify(style.Center), style.Position(style.Relative)).Children(func() {
				a.nothingPlaying()
				a.singToasts(12)
			})
		}, func() { a.singBody(panels) })
	})
}

func (a *App) nothingPlaying() {
	ui.Show(func() bool { return a.opening.Get() == nil }, func() {
		ui.Text(a.label("phone.nothingPlaying")).Style(style.FontSize(font(17)), style.TextColor(dimColor), style.Wrap(true), style.TextAlign(style.Center))
	}, func() {
		ui.Spinner().Label(a.label("player.loading")).Style(style.Size(style.Px(28), style.Px(28)), style.TextColor(dimColor))
	})
}

func (a *App) singBar(p *singPanels) {
	ui.Row().Style(style.Width(style.Fill), style.MinHeight(touch), style.PaddingX(12), style.Align(style.Center), style.NoShrink(true)).Children(func() {
		iconButton(a.label("common.close"), touch, func() { icon(uikit.IconChevronDown, 26, inkColor) }).OnClick(a.host.closeLyrics)
		ui.Column().Style(style.Grow(1), style.Basis(style.Px(0)), style.MinWidth(0), style.Gap(1)).Children(func() {
			line := func(text func() string, attrs ...style.Attr) {
				ui.Text(text).Style(style.Width(style.Fill), style.SingleLine(true), style.TextAlign(style.Center)).Style(attrs...)
			}
			ui.Show(func() bool { return !a.idle() || a.opening.Get() != nil }, func() {
				line(a.playingTitle, style.FontSize(font(16)), style.FontWeight(style.Semibold), style.TextColor(inkColor))
				line(a.playingArtist, style.FontSize(font(13)), style.TextColor(dimColor))
			})
		})
		a.phoneLyricsButton(p)
	})
}

// singToasts lie at the bottom of the lyrics, which end above the controls or
// the sound panel, or of the page while no song is loaded.
func (a *App) singToasts(side float32) {
	a.toasts(func() style.Attr { return style.Of(style.Left(side), style.Right(side), style.Bottom(8)) })
}

func (a *App) singBody(p *singPanels) {
	window := ui.Current().Size()
	safe := ui.Current().SafeArea()
	soundHeight, below := ui.NewSignal(float32(0)), ui.NewSignal(float32(0))
	follow := ui.NewSignal(0)
	ui.Box().Style(
		style.Grow(1), style.Basis(style.Px(0)), style.MinHeight(0), style.MarginX(singSide-stageMargin), style.Position(style.Relative), style.Overflow(style.Clip),
	).Children(func() {
		// The shared lyrics say some things once, as they are made.
		ui.DynamicOn(a.store.Locale.Get, func(string) { stage.MobilePlaybackStage(a.store, p.landscape, follow) })
		fade(pageFadeDown, style.Top(0), style.Height(24))
		fade(pageFadeUp, style.Bottom(0), style.Height(24))
		a.singToasts(12 + stageMargin - singSide)
	})
	// Leave room for whichever sheet covers the controls.
	ui.Box().Style(style.NoShrink(true), style.Height(func() float32 {
		if p.lyrics.Get() && !p.landscape() {
			return max(0, p.height.Get()-safe.Get().Bottom)
		}
		return pick(p.sound.Get(), max(soundHeight.Get()-safe.Get().Bottom-below.Get(), 0), 0)
	}))
	ui.Show(func() bool { return !p.lyrics.Get() }, func() {
		ui.DynamicOn(p.landscape, func(wide bool) {
			controls := ui.Column().Style(style.Width(style.Fill), style.PaddingX(singSide), style.Gap(pick(wide, float32(0), 14)), style.NoShrink(true), style.PaddingBottom(func() float32 { return max(16-safe.Get().Bottom, 4) })).Children(func() {
				a.seekBar(!wide)
				ui.Row().Role(ui.RoleGroup).Label(a.label("a11y.playbackControls")).Style(style.Width(style.Fill), style.Align(style.Center), style.Justify(style.SpaceBetween), style.PaddingX(func() float32 {
					if wide {
						return max(0, (window.Get().Width-safe.Get().Left-safe.Get().Right-2*singSide-400)/2)
					}
					return 0
				})).Children(func() {
					button := a.soundButton(52, style.Background(fieldColor))
					button.Expanded(p.sound).OnClick(func() {
						button.Focus(ui.FocusOptions{NoRing: true})
						p.lyrics.Set(false)
						p.sound.Set(true)
					})
					a.startOverButton(52)
					a.playButton(pick(wide, float32(54), 76), pick(wide, float32(24), 32), onInkColor, style.Background(inkColor))
					a.nextButton(52)
					ui.Box().Style(style.Width(52), style.NoShrink(true)).Children(func() {
						if runtime.GOOS == "android" {
							a.phoneLyricsButton(p)
						}
					})
				})
			})
			size := controls.Size()
			ui.Watch(func() float32 { return size.Get().Height }, func(height, _ float32) { below.Set(height) })
		})
	})
	a.soundSheet(p, soundHeight)
	a.phoneLyricsPanel(p, func() { follow.Set(follow.Peek() + 1) })
}

// soundSheet is the sound panel at the bottom of a phone, whose height it tells.
// Nothing dims the lyrics behind it.
func (a *App) soundSheet(p *singPanels, height *ui.Signal[float32]) {
	open := p.sound
	window, safe := ui.Current().Size(), ui.Current().SafeArea()
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		// The modal backdrop receives taps intended for the lyrics button.
		backdrop.Style(style.Justify(style.End), style.Align(style.Stretch)).OnPointer(func(event ui.PointerEvent) {
			if event.Kind != ui.PointerRelease || panel.Bounds().Contains(event.Window) {
				return
			}
			open.Set(false)
			if a.phoneLyricsAvailable() && p.button.Bounds().Contains(event.Window) {
				p.openLyrics()
			}
		})
		panel.Label(a.label("mobile.sound")).Style(style.MaxHeight(func() float32 { return window.Get().Height - safe.Get().Top - touch }))
		bottomSheet(panel, open, height)
		a.panelHeading(open, a.soundTitle)
		ui.ScrollView().Style(style.MinHeight(0), style.Width(style.Fill), style.Gap(18)).Children(a.soundBody)
	})
}

// bottomSheet gives a panel the shape of a native bottom sheet on a phone:
// a grabber along its top, and a drag that follows the finger and dismisses
// the panel when it goes far enough or goes fast enough.
//
// The drag is on the panel, which is the scroll view's parent. MyGo hands a
// vertical pan to the panel only once the scroll view is at its top and the
// finger keeps pulling down, so scrolling the content comes first and a
// pull from the top drags the panel. That is the rule the design asks for,
// and it comes from the engine rather than from a guess.
func bottomSheet(panel ui.Element, open *ui.Signal[bool], height *ui.Signal[float32]) {
	safe := ui.Current().SafeArea()
	size, offset := panel.Size(), ui.NewSignal(ui.Point{})
	// How far the finger pulled the panel down, kept between the drag and
	// its end.
	var sheetPulled float32
	ui.Watch(func() float32 { return size.Get().Height }, func(now, _ float32) { height.Set(now) })
	animation := sheetSpring()
	if ui.Current().Preferences().ReduceMotion {
		animation = sheetRest()
	}
	panel.Style(style.NoShrink(true),
		style.PaddingTop(10), style.PaddingX(singSide), style.PaddingBottom(func() float32 { return safe.Get().Bottom + 8 }), style.Gap(18),
		style.Radius(32, 32, 0, 0), style.Background(panelColor), style.BorderWidth(1, 0, 0, 0), style.BorderColor(barEdge),
		style.Shadow(style.BoxShadow{Y: -4, Blur: 24, Color: style.RGBA(0, 0, 0, 0.12)}),
		ui.Animate(&ui.Transition{
			Animation: ui.Animation{Duration: 200 * time.Millisecond}, Pose: true,
			// The panel leaves the screen over 250 ms, eased out, as the
			// design asks.
			ExitDuration: sheetDismissDuration,
		}),
		style.Enter(style.TranslatePercent(0, 100)), style.Exit(style.TranslatePercent(0, 100)),
	).Draggable(offset, ui.DraggableOptions{
		Axis: style.Vertical,
		// Only downward: the sheet never rubber-bands upward.
		Bounds: &ui.Rect{H: 2000},
		Rigid:  true,
		// Where it comes to rest: back where it was, unless the finger
		// pulled the panel down more than a quarter of it, in which case it
		// goes on out of sight.
		Snap: func(ui.Point) ui.Point {
			pulled := offset.Peek().Y
			// How far the finger pulled it down, kept for the fling below.
			sheetPulled = pulled
			if pulled > size.Get().Height*sheetDismissFraction {
				return ui.Point{Y: size.Get().Height}
			}
			return ui.Point{}
		},
		Animation: animation,
		OnDragEnd: func(velocity ui.Point) {
			// The panel has already gone where it rests. If that was out of
			// sight, it is dismissed.
			if sheetPulled > size.Get().Height*sheetDismissFraction {
				open.Set(false)
				return
			}
			// A short drag that was let go fast is a fling, and it dismisses
			// the panel however short it was.
			if velocity.Y > sheetFlingVelocity && sheetPulled > sheetFlingDistance {
				open.Set(false)
			}
		},
	}).Children(sheetGrabber())
}

func (a *App) panelHeading(open *ui.Signal[bool], title func()) {
	ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(12), style.Wrap(font(16) > 20), style.NoShrink(true), style.Background(panelColor), style.PaddingBottom(12), style.ZIndex(2)).Children(func() {
		title()
		ui.ButtonBase().Label(a.label("phone.done")).Style(
			style.MinHeight(touch), style.NoShrink(true), style.PaddingX(18), style.Radius(touch/2), style.Background(chosenColor), style.Pressed(style.Opacity(0.7)),
		).OnClick(func() { open.Set(false) }).Children(func() {
			ui.Text(a.label("phone.done")).Style(style.FontSize(font(16)), style.FontWeight(style.Semibold), style.TextColor(inkColor), style.SingleLine(true))
		})
	})
}
