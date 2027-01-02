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
	gearIcon   = drawing(`<path d="M19.77 10.10L22.35 10.22L22.35 13.78L19.77 13.90L18.84 16.15L20.57 18.06L18.06 20.57L16.15 18.84L13.90 19.77L13.78 22.35L10.22 22.35L10.10 19.77L7.85 18.84L5.94 20.57L3.43 18.06L5.16 16.15L4.23 13.90L1.65 13.78L1.65 10.22L4.23 10.10L5.16 7.85L3.43 5.94L5.94 3.43L7.85 5.16L10.10 4.23L10.22 1.65L13.78 1.65L13.90 4.23L16.15 5.16L18.06 3.43L20.57 5.94L18.84 7.85Z"/><circle cx="12" cy="12" r="3.5"/>`)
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
