package mobile

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/thedavidweng/openkara/internal/ui/uikit"
)

func drawing(body string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">` + body + `</svg>`))
}

var (
	peopleIcon = drawing(`<circle cx="9" cy="8" r="4"/><path d="M2 20.500v-1.500a5 5 0 0 1 5-5h4a5 5 0 0 1 5 5v1.500"/><path d="M16.500 4.300a4 4 0 0 1 0 7.400"/><path d="M19 14.500a5 5 0 0 1 3 4.500v1.500"/>`)
	soundIcon  = drawing(`<path d="M6 4v9M6 17v3M12 4v3M12 11v9M18 4v11M18 19v1M3.500 15h5M9.500 9h5M15.500 17h5"/>`)
	plusIcon   = drawing(`<path d="M12 5v14M5 12h14"/>`)
	minusIcon  = drawing(`<path d="M5 12h14"/>`)
	gearIcon   = drawing(`<circle cx="12" cy="12" r="3.500"/><path d="M12 2.500v3M12 18.500v3M2.500 12h3M18.500 12h3M5.300 5.300l2.100 2.100M16.600 16.600l2.100 2.100M5.300 18.700l2.100-2.100M16.600 7.400l2.100-2.100"/>`)
	importIcon = drawing(`<path d="M12 3.5v11M7.500 10l4.500 4.500 4.500-4.500M4 15v3a2.500 2.500 0 0 0 2.500 2.500h11a2.500 2.500 0 0 0 2.500-2.500v-3"/>`)
)

func icon(name uikit.IconName, size float32, color style.Color) ui.Element {
	return uikit.Icon(name, size).Style(style.TextColor(color))
}

func iconButton(label func() string, size float32, face func(), attrs ...style.Attr) ui.Element {
	return ui.ButtonBase().Label(label).Style(
		style.Size(style.Px(size), style.Px(size)), style.NoShrink(true), style.Radius(size/2),
		style.Align(style.Center), style.Justify(style.Center), style.Pressed(style.Opacity(0.6)),
	).Style(attrs...).Children(face)
}
