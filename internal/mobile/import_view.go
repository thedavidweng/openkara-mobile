package mobile

import (
	"path/filepath"
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/thedavidweng/openkara/internal/model"
	"github.com/thedavidweng/openkara/internal/ui/uikit"
)

var optionColor = shade("#101012", "#ffffff")

func (a *App) importButton() ui.Element {
	busy := a.imp.importing
	label := a.label("mobile.import.add")
	button := ui.ButtonBase().Label(label).Style(
		style.MinWidth(84), style.MinHeight(touch), style.PaddingX(12), style.PaddingY(6), style.Gap(5), style.Radius(999), style.Background(fieldColor),
		style.Align(style.Center), style.Justify(style.Center), style.Pressed(style.Opacity(0.6)), style.Disabled(style.Opacity(0.35)),
	).Children(func() {
		icon(uikit.IconPlus, 18, inkColor).Style(style.NoShrink(true))
		ui.Text(label).Style(style.MinWidth(0), style.FontSize(font(17)), style.FontWeight(style.Semibold), style.TextColor(inkColor), style.Wrap(true))
	})
	button.Disabled(busy).OnClick(a.imp.openChoice)
	a.imp.anchor = button
	ui.Show(func() bool { return a.tablet && a.imp.layout.Get() != Phone }, func() {
		ui.PopoverBase(button, a.imp.choice, func(panel ui.Element) {
			panel.Label(a.label("mobile.import.add")).Style(
				style.Width(340), style.MaxHeight(480), style.Overflow(style.Scroll), style.Radius(24), style.Padding(16), style.Background(pageColor),
			)
			a.choiceBody(false)
		}, ui.Placement{Side: ui.SideBottom, Align: style.End, Offset: 8, EdgeMargin: 12})
	})
	return button
}

func (a *App) showImport() bool {
	return a.library.playlist.Get() == "" && !a.drive.active()
}

func (a *App) emptyLibrary() bool {
	return len(a.store.Songs.Get()) == 0 && len(a.store.Playlists.Get()) == 0 && a.store.LibraryStatus.Get().Ready
}

func (a *App) importCard(look *listLook) {
	card := a.imp.card.Get()
	if card.kind == cardNone {
		return
	}
	if card.kind == cardInterrupted {
		card.title = a.text("mobile.import.failedTitle")
		card.second = a.text("mobile.import.interruptedBody")
	}
	if card.kind == cardSongs || card.kind == cardFolder {
		a.imp.announceProgress(card.percent)
	}
	pad := look.gap
	ui.Column().Role(ui.RoleStatus).Label(card.title).Style(
		style.MarginLeft(look.left), style.MarginRight(look.right), style.MarginBottom(pad),
		style.Radius(16), style.Background(fieldColor), style.Padding(14, 16, 16, 16), style.Gap(0), slides(),
	).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Align(style.Start), style.Gap(8), adaptiveRow()).Children(func() {
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(4)).Children(func() {
				ui.Text(card.title).Style(style.FontSize(font(16)), style.FontWeight(style.Semibold), style.TextColor(inkColor), style.Wrap(true))
				if card.second != "" {
					ui.Text(card.second).Style(style.FontSize(font(13)), style.TextColor(dimColor), style.FontFeatures("tnum"), style.Wrap(true))
				}
			})
			switch {
			case card.kind == cardPreparing || card.kind == cardSongs || card.kind == cardFolder:
				ui.ButtonBase().Label(a.label("common.cancel")).Style(
					style.MinHeight(touch), style.PaddingY(6), style.PaddingX(8), style.Align(style.Center), style.NoShrink(true),
				).OnClick(a.imp.cancelImport).Children(func() {
					ui.Text(a.label("common.cancel")).Style(style.Wrap(true), style.TextAlign(style.Center), style.FontSize(font(15)), style.FontWeight(style.Semibold), style.TextColor(inkColor))
				})
			case card.canClose:
				iconButton(a.label("common.close"), touch, func() { icon(uikit.IconClose, 18, dimColor) }).OnClick(a.imp.closeCard)
			}
		})
		if card.kind == cardPreparing || card.kind == cardSongs || card.kind == cardFolder {
			a.importBar(&card)
			ui.Text(a.label("mobile.import.keepOpen")).Style(style.FontSize(font(13)), style.TextColor(dimColor), style.Wrap(true))
		}
		if card.kind == cardWaitSwitch {
			ui.Text(a.label("mobile.import.switchHint")).Style(style.FontSize(font(13)), style.TextColor(dimColor), style.Wrap(true), style.MarginTop(10))
			ui.ButtonBase().Label(a.label("mobile.import.switchNow")).Style(
				style.MinHeight(touch), style.PaddingY(6), style.PaddingX(20), style.Radius(22), style.Align(style.Center), style.Justify(style.Center),
				style.Background(inkColor), style.MarginTop(12), style.Pressed(style.Opacity(0.7)),
			).OnClick(a.imp.switchNow).Children(func() {
				ui.Text(a.label("mobile.import.switchNow")).Style(style.Wrap(true), style.TextAlign(style.Center), style.FontSize(font(15)), style.FontWeight(style.Semibold), style.TextColor(onInkColor))
			})
		}
		if card.canRetry {
			ui.ButtonBase().Label(a.label("common.retry")).Style(
				style.MinHeight(touch), style.PaddingY(6), style.PaddingX(20), style.Radius(22), style.Align(style.Center),
				style.Background(inkColor), style.MarginTop(12),
			).OnClick(a.imp.retry).Children(func() {
				ui.Text(a.label("common.retry")).Style(style.Wrap(true), style.TextAlign(style.Center), style.FontSize(font(15)), style.FontWeight(style.Semibold), style.TextColor(onInkColor))
			})
		}
		if len(card.skips) > 0 {
			ui.Box().Style(style.Height(1), style.Background(barEdge), style.MarginTop(12), style.MarginBottom(10))
			ui.Text(a.plural("mobile.import.skipped_", len(card.skips))).Style(style.FontSize(font(13)), style.FontWeight(style.Semibold), style.TextColor(inkColor), style.Wrap(true))
			for _, skip := range card.skips {
				ui.Column().Style(style.Width(style.Fill), style.Gap(2), style.PaddingTop(8)).Children(func() {
					ui.Text(skip.name).Style(style.FontSize(font(15)), style.TextColor(inkColor), listLabel())
					ui.Text(skip.reason).Style(style.FontSize(font(13)), style.TextColor(dimColor), style.Wrap(true))
				})
			}
		}
	})
}

func (a *App) importBar(card *cardState) {
	value := -1.0
	if card.kind != cardPreparing && card.total > 0 {
		value = float64(card.done) / float64(card.total)
	}
	reduce := ui.Current().Preferences().ReduceMotion
	bar := ui.ProgressBar(func() float64 {
		if card.kind == cardPreparing && reduce {
			return 1
		}
		return value
	})
	bar.Label(func() string {
		return fill(a.text("mobile.import.progressA11y"), "{{percent}}", strconv.Itoa(card.percent))
	}).Style(
		style.Width(style.Fill), style.Height(6), style.Radius(3), style.MarginTop(14), style.MarginBottom(10),
		style.Background(chosenColor), style.TextColor(inkColor),
		style.Opacity(func() float32 {
			if card.kind == cardPreparing && reduce {
				return 0.4
			}
			return 1
		}),
	)
}

func (a *App) phoneSheet() bool {
	return !a.tablet || a.imp.layout.Get() == Phone
}

func (a *App) sheets() {
	a.drive.sheet()
	ui.Show(func() bool { return a.imp.choice.Get() && a.phoneSheet() }, func() {
		a.bottomSheet(a.imp.choice, a.label("mobile.import.add"), func() { a.choiceBody(true) })
	})
	ui.Show(func() bool { return a.imp.switcher.Get() && a.phoneSheet() }, func() {
		a.bottomSheet(a.imp.switcher, a.label("libraryRecovery.switchLibrary"), a.switchBody)
	})
	ui.Show(func() bool { return a.imp.switcher.Get() && !a.phoneSheet() && a.imp.hasSwitch }, func() {
		ui.PopoverBase(a.imp.switchAt, a.imp.switcher, func(panel ui.Element) {
			panel.Label(a.label("libraryRecovery.switchLibrary")).Style(
				style.Width(340), style.MaxHeight(480), style.Overflow(style.Scroll), style.Radius(24), style.Padding(16), style.Background(pageColor),
			)
			ui.Text(a.label("libraryRecovery.switchLibrary")).Role(ui.RoleHeading).AutoFocus(ui.FocusOptions{NoRing: true}).Style(style.Wrap(true), style.FontSize(font(17)), style.FontWeight(style.Bold), style.TextColor(inkColor), style.MarginBottom(12))
			a.switchBody()
		}, ui.Placement{Side: ui.SideBottom, Align: style.Start, Offset: 8, EdgeMargin: 12})
	})
}

func (a *App) bottomSheet(open *ui.Signal[bool], title func() string, body func()) {
	safe := ui.Current().SafeArea()
	hide := func() { open.Set(false) }
	ui.DialogBase(open, func(back, panel ui.Element) {
		back.Style(
			style.Justify(style.End), style.Align(style.Center),
			style.PaddingLeft(20), style.PaddingRight(20),
			style.Background(style.RGBA(0, 0, 0, 0.4)),
		)
		panel.Style(
			style.Width(style.Fill), style.Radius(32), style.Background(pageColor),
			style.Padding(12, 16, 20, 16),
			style.PaddingBottom(func() float32 { return 20 + safe.Get().Bottom }),
			style.MaxHeight(func() float32 { return ui.Current().Size().Get().Height - safe.Get().Top - 44 }),
			style.Overflow(style.Scroll),
			slides(),
		)
		ui.Box().Style(style.Width(38), style.Height(5), style.Radius(2.5), style.Background(chosenColor), style.AlignSelf(style.Center), style.MarginBottom(12))
		ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(8), adaptiveRow()).Children(func() {
			ui.Text(title).Role(ui.RoleHeading).AutoFocus(ui.FocusOptions{NoRing: true}).Style(
				style.Grow(1), style.MinWidth(0), style.FontSize(font(22)), style.FontWeight(style.Bold), style.TextColor(inkColor), style.Wrap(true),
			)
			ui.ButtonBase().Label(a.label("common.close")).Style(style.MinHeight(touch), style.PaddingY(6), style.PaddingX(8), style.Align(style.Center)).OnClick(hide).Children(func() {
				ui.Text(a.label("common.close")).Style(style.FontSize(font(16)), style.TextColor(inkColor), style.Wrap(true))
			})
		})
		body()
	})
}

func (a *App) choiceBody(sheet bool) {
	if !sheet {
		ui.Text(a.label("mobile.import.add")).Role(ui.RoleHeading).AutoFocus(ui.FocusOptions{NoRing: true}).Style(
			style.Wrap(true), style.FontSize(font(17)), style.FontWeight(style.Semibold), style.TextColor(inkColor), style.MarginBottom(10),
		)
	}
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fit), style.Gap(10), style.MarginTop(pick(sheet, float32(12), 0))).Children(func() {
		a.choiceOption(uikit.IconMusic, "mobile.import.songs", "mobile.import.songsHint", a.imp.chooseSongs)
		a.choiceOption(uikit.IconFolder, "mobile.import.library", "mobile.import.libraryHint", a.imp.chooseFolder)
		a.choiceOption(uikit.IconGlobe, "mobile.drive.connect", "mobile.drive.hint", a.drive.start)
	})
}

func (a *App) choiceOption(mark uikit.IconName, title, hint string, click func()) {
	ui.ButtonBase().Label(a.label(title)).Style(
		style.Width(style.Fill), style.MinHeight(touch), style.Radius(16), style.Background(optionColor),
		style.Padding(16), style.Gap(14), style.Align(style.Center), style.Pressed(style.Opacity(0.7)),
	).OnClick(click).Children(func() {
		icon(mark, 24, inkColor)
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(4)).Children(func() {
			ui.Text(a.label(title)).Style(style.FontSize(font(16)), style.FontWeight(style.Semibold), style.TextColor(inkColor), style.Wrap(true))
			ui.Text(a.label(hint)).Style(style.FontSize(font(13)), style.TextColor(dimColor), style.FixedLineHeight(font(13)*18/13), style.Wrap(true))
		})
	})
}

func (a *App) switchBody() {
	libs := a.imp.ordered()
	ui.Column().Style(style.Width(style.Fill), style.NoShrink(true), style.Radius(16), style.Background(optionColor), style.Overflow(style.Clip)).Children(func() {
		for i := range libs {
			a.libraryRow(&libs[i], i > 0)
		}
	})
	a.drive.controls()
}

func (a *App) libraryRow(lib *model.RegisteredLibrary, line bool) {
	active := lib.ID == a.imp.activeID()
	name := a.imp.libName(lib)
	second := a.drive.text("readonly")
	if lib.ID != driveID {
		second = a.plural("mobile.import.songCount_", a.imp.songCount(lib))
	}
	if active {
		second += " · " + a.text("settings.library.active")
	}
	if line {
		ui.Box().Style(style.Height(1), style.Background(barEdge), style.MarginLeft(48))
	}
	ui.Row().Style(style.Width(style.Fill), style.MinHeight(60), style.Align(style.Center), style.PaddingLeft(14)).Children(func() {
		ui.ButtonBase().Label(func() string { return a.sentence(a.text("libraryRecovery.switchLibrary"), name) }).Style(
			style.Grow(1), style.MinWidth(0), style.MinHeight(60), style.PaddingY(6), style.Align(style.Center), style.Gap(12), style.Pressed(style.Opacity(0.7)),
		).OnClick(func() { a.imp.pickLibrary(lib.ID) }).Children(func() {
			ui.Box().Style(style.Width(22), style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
				if active {
					icon(uikit.IconCheck, 18, inkColor)
				}
			})
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(2)).Children(func() {
				ui.Text(name).Style(style.FontSize(font(16)), style.FontWeight(style.Semibold), style.TextColor(inkColor), listLabel())
				ui.Text(second).Style(style.FontSize(font(13)), style.TextColor(dimColor), listLabel())
			})
		})
		if lib.ID == driveID || filepath.Base(lib.RootPath) == "library" {
			ui.Box().Style(style.Width(touch))
			return
		}
		iconButton(func() string { return a.sentence(a.text("mobile.import.delete"), name) }, touch, func() {
			icon(uikit.IconTrash, 20, iconColor)
		}).OnClick(func() { a.imp.confirmDelete(lib) })
	})
}
