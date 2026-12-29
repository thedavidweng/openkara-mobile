package mobile

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/thedavidweng/openkara/internal/ui/stage"
	"github.com/thedavidweng/openkara/internal/ui/state"
	"github.com/thedavidweng/openkara/internal/ui/uikit"
)

const tabsMargin = 8

func (a *App) page(content func()) {
	useColors()
	ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Position(style.Relative), style.Background(pageColor)).Children(func() {
		content()
		a.overlays()
		a.sheets()
	})
}

func (a *App) libraryPage() {
	look := lookOf(Phone)
	a.page(func() { a.list(a.library, &look) })
}

// playlistPage lists the songs of the playlist l shows, below the system's bar
// with its name.
func (a *App) playlistPage(l *songList) func() {
	look := lookOf(Phone)
	look.bare = true
	return func() { a.page(func() { a.list(l, &look) }) }
}

func (a *App) comingPage(s section) func() {
	return func() { a.page(func() { a.coming(s, Phone) }) }
}

func sectionFace(s section, size float32, color style.Color) ui.Element {
	switch s {
	case onlineSection:
		return icon(uikit.IconGlobe, size, color)
	case roomSection:
		return uikit.SvgIcon(peopleIcon, size).Style(style.TextColor(color))
	default:
		return icon(uikit.IconMusic, size, color)
	}
}

func sectionKey(s section) string {
	return [...]string{"sidebar.library", "mobile.tab.online", "mobile.tab.room"}[s]
}

func (a *App) coming(s section, layout Layout) {
	look := lookOf(layout)
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.PaddingTop(a.belowBar(layout))).Children(func() {
		size := pick(layout == Phone, float32(34), 30)
		ui.Row().Style(style.Height(touch), style.Align(style.Center), style.PaddingLeft(look.left+look.start)).Children(func() {
			ui.Text(a.label(sectionKey(s))).Role(ui.RoleHeading).Style(style.FontSize(size), style.FontWeight(style.Bold), style.TextColor(inkColor))
		})
		ui.Column().Style(
			style.Grow(1), style.Align(style.Center), style.Justify(style.Center), style.Gap(12),
			style.Padding(0, 32), style.PaddingBottom(pick(layout == Phone, float32(80), 0)),
		).Children(func() {
			sectionFace(s, 44, dimColor)
			ui.Text(a.label(pick(s == onlineSection, "mobile.online.title", "mobile.room.title"))).Style(
				style.FontSize(20), style.FontWeight(style.Semibold), style.TextColor(inkColor), style.TextAlign(style.Center), style.Wrap(true), style.MarginTop(4),
			)
			ui.Text(a.label("mobile.comingLater")).Style(style.FontSize(15), style.TextColor(dimColor), style.TextAlign(style.Center), style.Wrap(true))
		})
	})
}

func singView(store *state.Store) func() {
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
