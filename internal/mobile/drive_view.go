package mobile

import (
	"os"
	"slices"
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/thedavidweng/openkara/internal/ui/uikit"
	"github.com/thedavidweng/openkara/mobile/internal/drive"
)

func (d *driveUI) text(key string) string { return d.app.text("mobile.drive." + key) }

func (d *driveUI) action(label string, primary bool, click func()) {
	ui.ButtonBase().Label(label).Style(style.Width(style.Fill), style.MinHeight(touch), style.Padding(10, 14), style.Radius(22), style.Align(style.Center), style.Justify(style.Center), style.Background(pick(primary, inkColor, fieldColor)), style.Pressed(style.Opacity(0.7))).OnClick(click).Children(func() {
		ui.Text(label).Style(style.FontSize(font(16)), style.FontWeight(style.Semibold), style.TextColor(pick(primary, onInkColor, inkColor)), style.Wrap(true), style.TextAlign(style.Center))
	})
}

func driveNote(label string) {
	ui.Text(label).Role(ui.RoleStatus).Style(style.FontSize(font(15)), style.TextColor(dimColor), style.Wrap(true), style.Width(style.Fill), style.FixedLineHeight(font(15)*21/15))
}

func (d *driveUI) sheet() {
	ui.Watch(d.panel.Get, func(visible, _ bool) {
		if !visible {
			if c := d.page.Peek().comparison; c != nil {
				go os.RemoveAll(c.root)
				d.page.Set(drivePage{})
			}
			d.stop()
		}
	})
	ui.Show(d.panel, func() {
		ui.Dynamic(func() {
			page := d.page.Get()
			if page.comparison != nil {
				d.compareBody(page.comparison)
				return
			}
			safe := ui.Current().SafeArea()
			ui.DialogBase(d.panel, func(back, panel ui.Element) {
				back.Style(style.Justify(pick(d.app.phoneSheet(), style.End, style.Center)), style.Align(style.Center), style.PaddingX(14), style.Background(style.RGBA(0, 0, 0, 0.4)))
				panel.Style(style.Width(style.Fill), style.MaxWidth(480), style.Radius(26), style.Background(pageColor), style.Padding(18), style.PaddingBottom(func() float32 { return 18 + safe.Get().Bottom }), style.MaxHeight(func() float32 { return ui.Current().Size().Get().Height - safe.Get().Top - 24 }), style.Overflow(style.Scroll))
				ui.Dynamic(func() {
					ui.Column().Style(style.Gap(12), style.Width(style.Fill), style.Height(style.Fit)).Children(func() {
						title := d.text("connect")
						if d.connected {
							title = d.text("chooseTitle")
							if page.loading != "" || page.problem != "" {
								title = d.text("title")
							}
						}
						ui.Row().Style(style.Align(style.Center), style.Gap(8), adaptiveRow()).Children(func() {
							ui.Text(title).Role(ui.RoleHeading).AutoFocus(ui.FocusOptions{NoRing: true}).Style(style.Grow(1), style.MinWidth(0), style.FontSize(font(22)), style.FontWeight(style.Bold), style.TextColor(inkColor), style.Wrap(true))
							if page.loading != "disconnecting" {
								ui.ButtonBase().Label(d.app.label("common.cancel")).Style(style.MinHeight(touch), style.PaddingX(6), style.Align(style.Center)).OnClick(d.close).Children(func() {
									ui.Text(d.app.label("common.cancel")).Style(style.Wrap(true), style.FontSize(font(16)), style.TextColor(inkColor))
								})
							}
						})
						d.body(&page)
					})
				})
			})
		})
	})
}

func (d *driveUI) body(p *drivePage) {
	switch {
	case p.loading != "":
		label := replaceTitle(d.text(p.loading), p.title)
		ui.Spinner().Label(label).Style(style.TextColor(dimColor))
		driveNote(label)
		return
	case p.problem != "":
		driveNote(d.text(p.problem))
		switch p.problem {
		case "auth":
			d.action(d.text("reconnect"), true, d.connect)
		case "offline", "changed", "unreadable":
			d.action(d.app.text("common.retry"), true, p.retry)
		case "forbidden", "notLibrary", "noDatabase", "version":
			d.action(d.text("browse"), true, func() { d.list(p.path[:max(0, len(p.path)-1)]) })
		}
		if d.connected && d.selected.Get().ID == "" {
			d.action(d.text("disconnect"), false, d.confirm)
		}
		return
	case !d.connected:
		driveNote(d.text("privacy"))
		d.action(d.text("continue"), true, d.connect)
		return
	}
	name := d.text("root")
	if n := len(p.path); n > 0 {
		name = p.path[n-1].Name
	}
	ui.Row().Style(style.Align(style.Center), style.Gap(10), adaptiveRow()).Children(func() {
		if n := len(p.path); n > 0 {
			ui.ButtonBase().Label(d.text("back")).Style(style.MinHeight(touch), style.MinWidth(touch), style.Align(style.Center)).OnClick(func() { d.list(p.path[:n-1]) }).Children(func() {
				ui.Text(d.text("back")).Style(style.Wrap(true), style.FontSize(font(16)), style.TextColor(dimColor))
			})
		}
		ui.Text(name).Style(style.Grow(1), style.MinWidth(0), style.FontSize(font(17)), style.FontWeight(style.Semibold), style.TextColor(inkColor), style.Wrap(true))
	})
	if len(p.folders) == 0 {
		driveNote(d.text("empty"))
	} else {
		names := make(map[string]int)
		for _, f := range p.folders {
			names[f.Name]++
		}
		labels := make(map[string]string)
		ordinal := make(map[string]int)
		for _, f := range p.folders {
			label := f.Name
			if names[f.Name] > 1 {
				ordinal[f.Name]++
				label += " · " + strconv.Itoa(ordinal[f.Name])
			}
			labels[f.ID] = label
		}
		rowHeight := max(54, font(16)*1.5+14)
		rows := ui.NewSignalFunc(p.folders, nil)
		ui.List(rows, func(f drive.Folder) string { return f.ID }, func(f drive.Folder, _ ui.ListRow) {
			ui.ButtonBase().Label(labels[f.ID]).Style(style.Width(style.Fill), style.MinHeight(rowHeight), style.PaddingY(6), style.Align(style.Center), style.Gap(12), style.PaddingX(12), style.Background(fieldColor), style.Pressed(style.Opacity(.65))).OnClick(func() { d.list(append(slices.Clone(p.path), f)) }).Children(func() {
				icon(uikit.IconFolder, 21, iconColor)
				ui.Text(labels[f.ID]).Style(style.Grow(1), style.MinWidth(0), style.FontSize(font(16)), style.TextColor(inkColor), listLabel())
				icon(uikit.IconChevronRight, 18, dimColor)
			})
		}).EstimatedRowHeight(rowHeight).Style(style.Width(style.Fill), style.Height(min(270, float32(len(p.folders))*rowHeight)), style.Radius(14))
	}
	if len(p.path) > 0 {
		d.action(d.text("choose"), true, func() { d.open(p.path) })
	} else {
		d.action(d.text("disconnect"), false, d.confirm)
	}
}

func (d *driveUI) controls() {
	f := d.selected.Get()
	if f.ID == "" {
		return
	}
	ui.Column().Style(style.MarginTop(12), style.Width(style.Fill), style.Gap(8)).Children(func() {
		driveNote(d.text("readonly"))
		if d.active() {
			d.action(d.text("refresh"), false, func() { d.app.imp.switcher.Set(false); d.open([]drive.Folder{f}) })
		}
		d.action(d.text("reselect"), false, func() { d.app.imp.switcher.Set(false); d.openMode([]drive.Folder{f}, true) })
		d.action(d.text("browse"), false, d.start)
		d.action(d.text("disconnect"), false, d.confirm)
	})
}
