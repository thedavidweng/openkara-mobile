package mobile

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/thedavidweng/openkara/internal/model"
	"github.com/thedavidweng/openkara/internal/ui/stage"
	"github.com/thedavidweng/openkara/internal/ui/uikit"
)

// controlsHeight is the room iPadOS takes for the controls of a window that does
// not fill the screen, which its safe area leaves out.
const controlsHeight = 32

const narrowTop = 8

// stageMargin is what the shared lyrics leave at their sides.
const stageMargin = 40

// belowBar follows the room a page leaves at the top, below the system's bar.
func (a *App) belowBar(l Layout) func() float32 {
	safe := ui.Current().SafeArea()
	return func() float32 {
		switch {
		case !a.tablet:
			return 3
		case l == Phone:
			return narrowTop // The rest stays above the list as it scrolls.
		default:
			return max(32-safe.Get().Top, narrowTop)
		}
	}
}

// belowControls follows the room the controls of the window take, if it has any.
func (a *App) belowControls() func() float32 {
	size := ui.Current().Size()
	return func() float32 {
		now := size.Get()
		width, height := a.host.screen()
		fills := min(now.Width, now.Height) >= min(width, height) && max(now.Width, now.Height) >= max(width, height)
		return pick(fills, float32(0), controlsHeight)
	}
}

// tabletView is the one window of a tablet, whose layout follows its width.
func (a *App) tabletView() {
	useColors()
	size := ui.Current().Size()
	layout := ui.NewMemo(func() Layout { return LayoutFor(true, size.Get().Width) })
	ui.Watch(layout.Get, func(now, _ Layout) {
		if now != Phone {
			a.host.closeLyrics() // They are beside the list now.
		}
	})
	ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Position(style.Relative)).Children(func() {
		ui.DynamicOn(layout.Get, func(l Layout) {
			a.imp.layout.Set(l)
			if l == Phone {
				a.narrow()
				return
			}
			a.columns(l, func() (sidebar, list, lyrics float32) { return l.Columns(size.Get().Width) })
		})
		a.sheets()
	})
}

// narrow is a phone's page with tabs of its own: a system bar cannot come and
// go with the width of the window.
func (a *App) narrow() {
	top, controls := a.belowBar(Wide), a.belowControls()
	ui.Box().Style(
		style.Position(style.Absolute), style.Left(0), style.Right(0), style.Top(func() float32 { return top() + controls() - narrowTop }), style.Bottom(0), style.Overflow(style.Clip),
	).Children(func() {
		ui.DynamicOn(a.section.Get, func(s section) {
			if s == librarySection {
				look := lookOf(Phone)
				a.list(a.library, &look)
				return
			}
			a.coming(s, Phone)
		})
	})
	a.overlays()
	keyboard := ui.Current().SafeArea()
	tabs := ui.Row().Role(ui.RoleTabList).FocusGroup(ui.Horizontal).Style(
		style.Position(style.Absolute), style.Left(12), style.Right(12), style.Bottom(tabsMargin), style.Height(tabsHeight), style.Padding(3),
		style.Radius(30), style.Background(fieldColor), style.BorderWidth(1), style.BorderColor(tabsEdge),
		style.Invisible(func() bool { return keyboard.Get().Bottom >= keyboardFrom }),
	)
	tabs.Children(func() {
		for _, s := range []section{librarySection, onlineSection, roomSection} {
			chosen := func() bool { return a.section.Get() == s }
			color := style.TextColor(func() style.Color { return pick(chosen(), inkColor, iconColor) })
			ui.ButtonBase().Role(ui.RoleTab).Label(a.label(sectionKey(s))).AccessSelected(chosen).Style(
				style.Grow(1), style.Basis(style.Px(0)), style.Height(style.Fill), style.Radius(26), style.Direction(style.Vertical),
				style.Align(style.Center), style.Justify(style.Center), style.Gap(3),
				style.Background(func() style.Color { return pick(chosen(), chosenColor, style.Transparent) }),
			).OnClick(func() { a.section.Set(s) }).Children(func() {
				sectionFace(s, 21, iconColor).Style(color)
				if !enlargedText() {
					ui.Text(a.label(sectionKey(s))).Style(style.FontSize(font(11)), style.FontWeight(style.Semibold), style.SingleLine(true), color)
				}
			})
		}
	})
}

func (a *App) columns(l Layout, widths func() (sidebar, list, lyrics float32)) {
	safe := ui.Current().SafeArea()
	sidebar := func() float32 { w, _, _ := widths(); return w }
	middle := func() float32 {
		_, w, _ := widths()
		if a.lyricsAside.Get() {
			return max(240, w-200)
		}
		return w
	}
	// The sidebar's color goes on under the system's bars.
	ui.Box().Style(style.Position(style.Absolute), style.Left(0), style.Width(sidebar), style.Background(sidebarColor),
		style.Top(func() style.Length { return style.Offset(-safe.Get().Top) }), style.Bottom(func() style.Length { return style.Offset(-safe.Get().Bottom) }))
	ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Stretch)).Children(func() {
		ui.Column().Role(ui.RoleNavigation).Style(style.Width(sidebar), style.NoShrink(true)).Children(func() { a.sidebar(l) })
		ui.DynamicOn(a.section.Get, func(s section) {
			if s != librarySection {
				ui.Box().Style(style.Grow(1), style.Height(style.Fill)).Children(func() { a.coming(s, l) })
				return
			}
			look := lookOf(l)
			ui.Box().Style(style.Width(middle), style.Height(style.Fill), style.NoShrink(true), style.Position(style.Relative)).Children(func() {
				a.list(a.library, &look)
				a.toasts(func() style.Attr { return style.Of(style.Left(look.left), style.Right(look.right), style.Bottom(16)) })
			})
			a.lyricsCard(l)
		})
	})
}

func (a *App) sidebar(l Layout) {
	safe := ui.Current().SafeArea()
	top, controls := a.belowBar(l), a.belowControls()
	library := a.library
	ui.Column().Style(
		style.Overflow(pick(enlargedText(), style.Scroll, style.Clip)), style.Width(style.Fill), style.Height(style.Fill), style.PaddingX(12), style.Gap(4),
		style.PaddingTop(func() float32 { return top() + controls() }), style.PaddingBottom(func() float32 { return max(20-safe.Get().Bottom, 0) }),
	).Children(func() {
		for _, s := range []section{librarySection, onlineSection, roomSection} {
			a.sidebarItem(l, sectionKey(s), func(color style.Attr) { sectionFace(s, 21, sideColor).Style(color) }, func() bool {
				return a.section.Get() == s && (s != librarySection || l == Compact || library.playlist.Get() == "")
			}).OnClick(func() {
				if s == librarySection && (l == Wide || a.section.Peek() == s) {
					library.show(allSongs)
				}
				a.section.Set(s)
			})
		}
		playlists := func() {
			ui.Show(func() bool { return l == Wide && len(a.store.Playlists.Get()) > 0 }, func() { a.sidebarPlaylists() })
		}
		if enlargedText() {
			ui.Column().Style(style.Grow(1), style.NoShrink(true), style.Gap(4)).Children(playlists)
		} else {
			ui.ScrollView().Style(style.Grow(1), style.Basis(style.Px(0)), style.MinHeight(0), style.Gap(4)).Children(playlists)
		}
		a.settingsButton(a.sidebarItem(l, "settings.title", func(color style.Attr) { uikit.SvgIcon(gearIcon, 21).Style(color) }, a.settings.Get))
	})
}

func (a *App) sidebarItem(l Layout, key string, face func(color style.Attr), chosen func() bool) ui.Element {
	color := style.TextColor(func() style.Color { return pick(chosen(), inkColor, sideColor) })
	return ui.ButtonBase().Label(a.label(key)).AccessSelected(chosen).Style(
		style.Width(style.Fill), style.MinHeight(48), style.PaddingY(6), style.NoShrink(true), style.Radius(14), style.Gap(12), style.Align(style.Center),
		style.Justify(pick(l == Wide, style.Start, style.Center)), style.PaddingX(pick(l == Wide, float32(14), 0)),
		style.Background(func() style.Color { return pick(chosen(), chosenColor, style.Transparent) }), style.Pressed(style.Opacity(0.7)),
	).Children(func() {
		face(color)
		if l == Wide {
			ui.Text(a.label(key)).Style(style.FontSize(font(16)), style.FontWeight(style.Semibold), listLabel(), style.MinWidth(0), color)
		}
	})
}

func (a *App) sidebarPlaylists() {
	ui.Text(a.label("playlist.section")).Role(ui.RoleHeading).Style(style.Wrap(true), style.FontSize(font(13)), style.FontWeight(style.Semibold), style.TextColor(dimColor), style.Padding(20, 14, 4, 14))
	ui.For(a.store.Playlists.Get, func(playlist model.Playlist) string { return playlist.ID }, func(playlist model.Playlist) {
		chosen := func() bool { return a.section.Get() == librarySection && a.library.playlist.Get() == playlist.ID }
		ui.ButtonBase().Label(playlist.Name).AccessSelected(chosen).Style(
			style.Width(style.Fill), style.MinHeight(touch), style.PaddingY(6), style.NoShrink(true), style.Radius(12), style.PaddingX(14), style.Align(style.Center), style.Justify(style.Start),
			style.Background(func() style.Color { return pick(chosen(), chosenColor, style.Transparent) }), style.Pressed(style.Opacity(0.7)),
		).OnClick(func() {
			a.library.showPlaylist(a.store, playlist.ID)
			a.section.Set(librarySection)
		}).Children(func() {
			ui.Text(playlist.Name).Style(style.FontSize(font(15)), listLabel(), style.MinWidth(0), style.TextColor(func() style.Color { return pick(chosen(), inkColor, sideColor) }))
		})
	})
}

func (a *App) lyricsCard(l Layout) {
	window, safe := ui.Current().Size(), ui.Current().SafeArea()
	landscape := func() bool {
		size, insets := window.Get(), safe.Get()
		return size.Width-insets.Left-insets.Right > size.Height-insets.Top-insets.Bottom
	}
	side := pick(l == Wide, float32(28), 20)
	// The card reaches into the system's bars at the edges, its content does not.
	ui.Column().Style(
		style.Grow(1), style.Basis(style.Px(0)), style.MinWidth(0), style.Radius(28), style.Background(cardColor), style.Overflow(style.Clip),
		style.MarginRight(16), style.MarginTop(func() float32 { return 16 - safe.Get().Top }), style.MarginBottom(func() float32 { return 16 - safe.Get().Bottom }),
		style.Padding(24, side, 22, side), style.Gap(12),
	).Children(func() {
		ui.Show(a.idle, func() {
			ui.Box().Style(style.Grow(1), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
				a.nothingPlaying()
			})
		}, func() {
			sound := ui.NewSignal(false)
			lyricsOpen := ui.NewSignal(false)
			follow := ui.NewSignal(0)
			ui.Watch(sound.Get, func(on, was bool) {
				if on && !was {
					lyricsOpen.Set(false)
				}
			})
			ui.Watch(func() bool { return lyricsOpen.Get() && landscape() }, func(on, _ bool) { a.lyricsAside.Set(on) })
			ui.Row().Style(style.Align(style.Center), style.Gap(12), style.NoShrink(true)).Children(func() {
				a.cover(a.playing, 48, 12)
				names(a.playingTitle, a.playingArtist)
				ui.Row().Style(style.Align(style.Center), style.Gap(4), style.NoShrink(true), style.MarginRight(-12)).Children(func() {
					ui.Show(a.phoneLyricsAvailable, func() {
						a.lyricsPopover(lyricsOpen, sound, func() { follow.Set(follow.Peek() + 1) })
					})
					a.soundPopover(a.soundButton(48, style.Background(func() style.Color {
						return pick(sound.Get(), chosenColor, style.Transparent)
					})), sound)
				})
			})
			ui.Box().Style(style.Grow(1), style.Basis(style.Px(0)), style.MinHeight(0), style.MarginLeft(-stageMargin), style.MarginRight(func() float32 {
				// The panel hangs from the lyrics button. Keep a long line on its left.
				if lyricsOpen.Get() && landscape() {
					return lyricPopoverWidth + 60
				}
				return -side
			}), style.Position(style.Relative)).Children(func() {
				// The shared lyrics say some things once, as they are made.
				ui.DynamicOn(a.store.Locale.Get, func(string) { stage.MobilePlaybackStage(a.store, landscape, follow) })
				ui.Box().PassThrough(true).Style(style.Position(style.Absolute), style.Insets(style.Px(0)), style.Background(cardTint))
				fade(cardFadeDown, style.Top(0), style.Height(24))
				fade(cardFadeUp, style.Bottom(0), style.Height(24))
			})
			a.seekBar(false)
			ui.Row().Role(ui.RoleGroup).Label(a.label("a11y.playbackControls")).Style(style.Align(style.Center), style.Justify(style.Center), style.Gap(28), style.NoShrink(true)).Children(func() {
				a.startOverButton(48)
				a.playButton(64, 28, onInkColor, style.Background(inkColor))
				a.nextButton(48)
			})
		})
	})
}
