package mobile

type Layout int

const (
	// Phone is one column over a bar of tabs.
	Phone Layout = iota
	// Compact is a sidebar of icons, the list and the lyrics.
	Compact
	// Wide is a sidebar with names, the list and the lyrics.
	Wide
)

const (
	compactFrom = 700
	wideFrom    = 1000
)

// LayoutFor returns the layout of a window as wide as width. A phone keeps one
// column when it turns; a tablet follows the window, which it may share.
func LayoutFor(tablet bool, width float32) Layout {
	switch {
	case !tablet || width < compactFrom:
		return Phone
	case width < wideFrom:
		return Compact
	default:
		return Wide
	}
}

func (l Layout) Columns(width float32) (sidebar, list, lyrics float32) {
	switch l {
	case Wide:
		sidebar, list = 200, min(max(width*0.382, 360), 460)
	case Compact:
		sidebar, list = 72, width*0.4
	default:
		return 0, width, 0
	}
	return sidebar, list, width - sidebar - list
}
