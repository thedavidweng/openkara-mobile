package mobile

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/thedavidweng/openkara/internal/ui/uikit"
)

func (d *driveUI) compareBody(c *comparison) {
	sel := ui.NewSignal(c.initial)
	failed := 0
	for i := range c.items {
		if c.items[i].Err != nil {
			failed++
		}
	}
	window := ui.Current()
	ui.Dynamic(func() {
		size, safe := window.Size().Get(), window.SafeArea().Get()
		phone := d.app.phoneSheet()
		width, height := size.Width, size.Height
		cols := 1
		if !phone {
			width = min(pick(len(c.items) > 2, float32(1060), 800), width-safe.Left-safe.Right-48)
			height = min(760, height-safe.Top-safe.Bottom-48)
			cols = max(1, min(3, len(c.items), int((width-56+12)/(285+12))))
		}
		ui.DialogBase(d.panel, func(back, panel ui.Element) {
			back.Style(style.Align(style.Center), style.Justify(style.Center), style.Background(style.RGBA(0, 0, 0, .4)))
			panel.Style(style.Width(width), style.Height(height), style.Background(pageColor))
			if phone {
				panel.Style(style.Padding(8+safe.Top, 20+safe.Right, 8+safe.Bottom, 20+safe.Left))
			} else {
				panel.Style(style.Padding(24, 28), style.Radius(22))
			}
			ui.Row().Style(style.NoShrink(true), style.Width(style.Fill), style.Align(style.Center), style.Gap(8)).Children(func() {
				ui.Text(d.text("compare")).Role(ui.RoleHeading).Style(style.Grow(1), style.MinWidth(0), style.Wrap(true), style.FontSize(font(22)), style.FontWeight(style.Bold), style.TextColor(inkColor))
				ui.ButtonBase().AutoFocus(ui.FocusOptions{NoRing: true}).Label(d.app.label("common.cancel")).OnClick(d.close).Style(style.MinHeight(touch), style.MinWidth(touch), style.Align(style.Center), style.Justify(style.Center), style.PaddingX(8)).Children(func() {
					ui.Text(d.app.label("common.cancel")).Style(style.FontSize(font(17)), style.TextColor(inkColor), style.Wrap(true))
				})
			})
			scrollHint := height-safe.Top-safe.Bottom < 700 || enlargedText() || failed > 0 || c.changed || c.same || len([]rune(d.text("compareHint"))) > 140
			if !scrollHint {
				d.compareHint(c, failed)
			}
			ui.Column().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0), style.Overflow(style.Scroll)).Children(func() {
				if scrollHint {
					d.compareHint(c, failed)
				}
				for start := 0; start < len(c.items); start += cols {
					ui.Row().Style(style.Width(style.Fill), style.NoShrink(true), style.Align(style.Start), style.Gap(12), style.MarginBottom(12)).Children(func() {
						for i := start; i < start+cols; i++ {
							ui.Column().Style(style.Width(0), style.Grow(1), style.MinWidth(0)).Children(func() {
								if i < len(c.items) {
									d.copyCard(c, i, sel, phone)
								}
							})
						}
					})
				}
			})
			d.copyFooter(c, sel, phone)
		})
	})
}

func (d *driveUI) compareHint(c *comparison, failed int) {
	path := d.text("title")
	if n := len(c.path); n > 0 {
		path += " / " + c.path[n-1].Name
	}
	ui.Column().Style(style.NoShrink(true), style.Width(style.Fill), style.MarginTop(14), style.MarginBottom(16), style.Gap(8)).Children(func() {
		ui.Text(path).Style(style.Width(style.Fill), style.Wrap(true), style.TextColor(inkColor), style.FontWeight(style.Semibold), style.FontSize(font(15)))
		var notes []string
		if len(c.items) > 1 {
			notes = append(notes, d.text("compareHint"))
		}
		if c.missing {
			notes = append(notes, d.text("missingChoice"))
		} else if c.changed {
			notes = append(notes, d.text("changed"))
		}
		if failed > 0 {
			notes = append(notes, d.text(pick(failed == len(c.items), "allFailed", "partial")))
		} else if c.same {
			notes = append(notes, d.text("same"))
		}
		if len(notes) > 0 {
			driveNote(strings.Join(notes, " "))
		}
	})
}

func copyDivider() {
	ui.Box().Style(style.Width(style.Fill), style.NoShrink(true), style.Height(1), style.Background(barEdge))
}

func (d *driveUI) copyFooter(c *comparison, sel *ui.Signal[int], phone bool) {
	ui.Column().Style(style.Width(style.Fill), style.NoShrink(true), style.Gap(12), style.Align(style.End)).Children(func() {
		copyDivider()
		label := d.text("confirmCopy")
		disabled := func() bool { i := sel.Get(); return i < 0 || i >= len(c.items) || c.items[i].Err != nil }
		button := ui.ButtonBase().Label(label).Disabled(disabled).OnClick(func() { d.useCopy(c, sel.Peek()) }).Style(style.MinWidth(160), style.MinHeight(pick(phone, float32(50), 44)), style.Padding(10, 18), style.Align(style.Center), style.Justify(style.Center), style.Radius(25), style.Background(func() style.Color { return pick(disabled(), fieldColor, inkColor) }), style.Pressed(style.Opacity(.7)))
		if phone {
			button.Style(style.Width(style.Fill))
		}
		button.Children(func() {
			ui.Text(label).Style(style.FontSize(font(17)), style.FontWeight(style.Semibold), style.Wrap(true), style.TextAlign(style.Center), style.TextColor(func() style.Color { return pick(disabled(), dimColor, onInkColor) }))
		})
	})
}

// The reader orders candidates by file ID. Continue after Z with AA, AB, ...
func copyLetter(i int) string {
	if i >= 26 {
		return copyLetter(i/26-1) + copyLetter(i%26)
	}
	return string(rune('A' + i))
}

func (d *driveUI) copyCard(c *comparison, i int, sel *ui.Signal[int], phone bool) {
	v := c.items[i]
	title := fill(d.text("copy"), "{n}", copyLetter(i))
	selected := func() bool { return sel.Get() == i && v.Err == nil }
	modified := ""
	if !v.Modified.IsZero() {
		modified = d.text("modified") + ":  " + v.Modified.Local().Format("2006/01/02   15:04")
	}
	count := fill(d.text("songs"), "{n}", strconv.Itoa(v.Count))
	if v.Err != nil {
		// A copy that could not be read shows why, not a song count.
		count = d.text(copyProblem(v.Err))
	}
	ui.Column().Style(style.Width(style.Fill), style.Radius(18), style.Background(panelColor), style.BorderWidth(2), style.BorderColor(func() style.Color { return pick(selected(), inkColor, panelColor) })).Children(func() {
		header := func() {
			ui.Column().Style(style.Width(style.Fill), style.Padding(20, 16, 14, 16), style.Gap(8)).Children(func() {
				ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(8)).Children(func() {
					ui.Text(title).Style(style.Grow(1), style.MinWidth(0), style.Wrap(true), style.FontSize(font(18)), style.FontWeight(style.Semibold), style.TextColor(inkColor))
					if v.Err == nil {
						ui.Box().Style(style.Width(23), style.Height(23), style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(12), style.BorderWidth(2), style.BorderColor(func() style.Color { return pick(selected(), inkColor, dimColor) }), style.Background(func() style.Color { return pick(selected(), inkColor, panelColor) })).Children(func() { ui.Show(selected, func() { icon(uikit.IconCheck, 16, onInkColor) }) })
					}
				})
				if modified != "" {
					ui.Text(modified).Style(style.Width(style.Fill), style.Wrap(true), style.FontSize(font(14)), style.TextColor(dimColor))
				}
				ui.Text(count).Style(style.Width(style.Fill), style.Wrap(true), style.FontSize(font(26)), style.FontWeight(style.Bold), style.TextColor(inkColor))
				if v.Err == nil && v.Partial {
					driveNote(d.text("examples"))
				}
			})
		}
		if v.Err != nil {
			header()
		} else {
			ui.ButtonBase().Label(strings.Join([]string{title, modified, count}, " · ")).AccessSelected(selected).OnClick(func() { sel.Set(i) }).Style(style.Width(style.Fill), style.Pressed(style.Opacity(.7))).Children(header)
		}
		if v.Err == nil && (v.Partial || c.same || len(c.items) == 1) {
			// The comparison basis is incomplete, so no unique song list is
			// published: the card already says so.
			return
		}
		ui.Column().Style(style.Width(style.Fill), style.Padding(0, 16, 4, 16)).Children(func() {
			copyDivider()
			if v.Err != nil {
				retry := d.app.text("common.retry")
				ui.ButtonBase().Label(retry+" · "+title).OnClick(func() { d.retryCopy(c, i, sel.Peek()) }).Style(style.Width(style.Fill), style.MinHeight(50), style.Align(style.Center), style.Pressed(style.Opacity(.7))).Children(func() {
					ui.Text(retry).Style(style.Wrap(true), style.FontSize(font(16)), style.FontWeight(style.Semibold), style.TextColor(inkColor))
				})
				return
			}
			d.uniqueSongs(v.Unique, phone)
		})
	})
}

func copyProblem(err error) string {
	switch key := driveProblem(err); key {
	case "unreadable", "notLibrary":
		return "format"
	case "auth", "version", "forbidden", "offline", "changed", "missing", "noDatabase":
		return key
	default:
		return "download"
	}
}

const copyPreview = 5

func (d *driveUI) uniqueSongs(names []string, phone bool) {
	n := len(names)
	label := fill(d.text("unique"), "{n}", strconv.Itoa(n))
	open := ui.NewSignal(!phone && n > 0 && n <= copyPreview)
	all := ui.NewSignal(false)
	ui.ButtonBase().Label(func() string { return label + " · " + d.text(pick(open.Get(), "less", "more")) }).Disabled(n == 0).OnClick(func() { open.Set(!open.Peek()) }).Style(style.Width(style.Fill), style.MinHeight(50), style.Gap(8), style.Align(style.Center), style.Pressed(style.Opacity(.7))).Children(func() {
		ui.Text(label).Style(style.Grow(1), style.MinWidth(0), style.Wrap(true), style.FontSize(font(15)), style.FontWeight(style.Semibold), style.TextColor(inkColor))
		if n > 0 {
			ui.Text(func() string { return pick(open.Get(), "−", "+") }).Style(style.FontSize(font(24)), style.TextColor(inkColor))
		}
	})
	ui.Show(open, func() {
		for i, name := range names[:min(copyPreview, n)] {
			copySong(i, name)
		}
		if n <= copyPreview {
			return
		}
		ui.Show(all, func() {
			indexes := make([]int, n-copyPreview)
			for j := range indexes {
				indexes[j] = j + copyPreview
			}
			ui.List(ui.NewSignalFunc(indexes, nil), func(j int) int { return j }, func(j int, _ ui.ListRow) { copySong(j, names[j]) }).EstimatedRowHeight(62).Style(style.Width(style.Fill), style.Height(min(280, float32(len(indexes))*font(17)*4)))
		})
		more := func() string { return d.text(pick(all.Get(), "less", "more")) }
		ui.ButtonBase().Label(more).OnClick(func() { all.Set(!all.Peek()) }).Style(style.Width(style.Fill), style.MinHeight(touch), style.Align(style.Center)).Children(func() {
			ui.Text(more).Style(style.Wrap(true), style.FontSize(font(15)), style.FontWeight(style.Semibold), style.TextColor(inkColor))
		})
	})
}

func copySong(i int, name string) {
	title, artist, _ := strings.Cut(name, " — ")
	ui.Row().Style(style.Width(style.Fill), style.PaddingY(10), style.Gap(12), style.Align(style.Center)).Children(func() {
		ui.Text(fmt.Sprintf("%02d", i+1)).Style(style.FontSize(font(13)), style.TextColor(dimColor))
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(4)).Children(func() {
			ui.Text(title).Style(style.Width(style.Fill), style.Wrap(true), style.FontSize(font(17)), style.FontWeight(style.Semibold), style.TextColor(inkColor))
			if artist != "" {
				ui.Text(artist).Style(style.Width(style.Fill), style.Wrap(true), style.FontSize(font(15)), style.TextColor(dimColor))
			}
		})
	})
}
