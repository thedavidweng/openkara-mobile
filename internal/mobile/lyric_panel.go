package mobile

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/thedavidweng/openkara/internal/ui/uikit"
)

var phoneLyricsIcon = drawing(`<path d="M4 7h16M4 12h10M4 17h16"/>`)

type singPanels struct {
	lyrics, sound *ui.Signal[bool]
	height        *ui.Signal[float32]
	landscape     func() bool
	right         func() float32
	button        ui.Element
}

func newSingPanels() *singPanels {
	window, safe := ui.Current().Size(), ui.Current().SafeArea()
	return &singPanels{
		lyrics: ui.NewSignal(false), sound: ui.NewSignal(false), height: ui.NewSignal(float32(0)),
		right: func() float32 { return safe.Get().Right },
		landscape: func() bool {
			size, insets := window.Get(), safe.Get()
			return size.Width-insets.Left-insets.Right > size.Height-insets.Top-insets.Bottom
		},
	}
}

const (
	lyricSideWidth = 350
	lyricSideEdge  = 48
)

func (p *singPanels) edge() float32 {
	// The island sits past the 48 pt the drawing used. Keep the panel clear of it.
	return max(lyricSideEdge, p.right()+12)
}

func (p *singPanels) inset() float32 {
	if !p.lyrics.Get() || !p.landscape() {
		return 0
	}
	// The dialog spans the window, but the song page is inside the safe area.
	return lyricSideWidth + p.edge() + 14 - p.right()
}

func (p *singPanels) openLyrics() {
	p.sound.Set(false)
	p.button.Focus(ui.FocusOptions{NoRing: true})
	p.lyrics.Set(true)
}

func (a *App) phoneLyricsAvailable() bool {
	doc := a.store.Lyrics.Get()
	return !a.idle() && !a.store.LyricsLoading.Get() && doc != nil && len(doc.Lines) > 0
}

func (a *App) phoneLyricsButton(p *singPanels) {
	ui.Box().Style(style.Width(touch), style.Height(touch), style.NoShrink(true)).Children(func() {
		ui.Show(a.phoneLyricsAvailable, func() {
			p.button = iconButton(a.label("a11y.lyricsControls"), touch, func() {
				uikit.SvgIcon(phoneLyricsIcon, 24).Style(style.TextColor(func() style.Color { return pick(p.lyrics.Get(), inkColor, iconColor) }))
			}, style.Background(func() style.Color { return pick(p.lyrics.Get(), chosenColor, style.Transparent) })).Expanded(p.lyrics).OnClick(p.openLyrics)
		})
	})
}

const lyricPopoverWidth = 360

func (a *App) lyricsPopover(open, sound *ui.Signal[bool], follow func()) {
	button := iconButton(a.label("a11y.lyricsControls"), 48, func() {
		uikit.SvgIcon(phoneLyricsIcon, 24).Style(style.TextColor(inkColor))
	}, style.Background(func() style.Color { return pick(open.Get(), chosenColor, style.Transparent) }))
	button.Expanded(open).OnClick(func() {
		opening := !open.Peek()
		if opening {
			sound.Set(false)
		}
		open.Set(opening)
	})
	window := ui.Current().Size()
	ui.PopoverBase(button, open, func(panel ui.Element) {
		panel.Label(a.label("phone.lyrics")).Style(
			style.Width(lyricPopoverWidth), style.MaxHeight(func() float32 { return max(280, window.Get().Height*0.7) }),
			style.Overflow(style.Scroll), style.Padding(20), style.Gap(18), style.Radius(24),
			style.Background(panelColor), style.BorderWidth(1), style.BorderColor(barEdge),
			style.Shadow(style.BoxShadow{Y: 8, Blur: 32, Color: style.RGBA(0, 0, 0, 0.25)}),
		)
		ui.Text(a.label("phone.lyrics")).Role(ui.RoleHeading).TabStop(false).FocusRing(false).AutoFocus(ui.FocusOptions{NoRing: true}).
			Style(style.FontSize(font(22)), style.FontWeight(style.Bold), style.TextColor(inkColor), style.Wrap(true))
		ui.Show(a.phoneLyricsAvailable, func() { a.lyricControls(follow) })
	}, ui.Placement{Side: ui.SideBottom, Align: style.End, Offset: 8, EdgeMargin: 16})
}

func (a *App) phoneLyricsPanel(p *singPanels, follow func()) {
	window, safe := ui.Current().Size(), ui.Current().SafeArea()
	// Recreate just the dialog on rotation; playback and the request signal survive.
	ui.DynamicOn(p.landscape, func(wide bool) {
		ui.DialogBase(p.lyrics, func(backdrop, panel ui.Element) {
			panel.Label(a.label("phone.lyrics"))
			if wide {
				backdrop.Style(
					style.Align(style.End), style.Justify(style.Center),
					style.PaddingRight(p.edge),
					style.PaddingTop(func() float32 { return max(float32(12), safe.Get().Top) }),
					style.PaddingBottom(func() float32 { return max(float32(12), safe.Get().Bottom) }),
				)
				panel.Style(
					style.Width(func() float32 {
						room := window.Get().Width - p.edge() - 24
						return min(lyricSideWidth, max(280, room))
					}),
					style.Height(func() float32 {
						insets := safe.Get()
						return window.Get().Height - max(float32(12), insets.Top) - max(float32(12), insets.Bottom)
					}),
					style.PaddingX(20), style.PaddingY(12), style.Gap(8), style.Radius(24),
					style.Background(panelColor), style.BorderWidth(1), style.BorderColor(barEdge),
					style.Shadow(style.BoxShadow{Y: 8, Blur: 32, Color: style.RGBA(0, 0, 0, 0.25)}),
				)
			} else {
				backdrop.Style(style.Justify(style.End), style.Align(style.Stretch))
				panel.Style(style.MaxHeight(func() float32 { return window.Get().Height * 0.62 }))
				// The grabber sits along the panel's top edge, above the
				// heading. A phone panel has one; the iPad's floating panel
				// does not.
				bottomSheet(panel, p.lyrics, p.height)
			}
			a.panelHeading(p.lyrics, func() {
				ui.Text(a.label("phone.lyrics")).Role(ui.RoleHeading).TabStop(false).FocusRing(false).AutoFocus(ui.FocusOptions{NoRing: true}).
					Style(style.FontSize(font(22)), style.FontWeight(style.Bold), style.TextColor(inkColor), style.Wrap(true), style.MinWidth(0))
			})
			ui.Box().Style(style.Grow(1), style.MinHeight(0), style.Width(style.Fill), style.Position(style.Relative)).Children(func() {
				ui.ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
					ui.Box().Style(style.Height(44))
					ui.Show(a.phoneLyricsAvailable, func() { a.lyricControls(follow) })
					ui.Box().Style(style.Height(36))
				})
				ui.Box().Style(style.Position(style.Absolute), style.Top(0), style.Left(0), style.Right(0), style.Height(44), style.Background(panelColor), style.ZIndex(3))
			})
		})
	})
}
