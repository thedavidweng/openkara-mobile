package mobile

import (
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/thedavidweng/openkara/internal/ui/uikit"
)

func settingsFont(base float32) style.Attr { return style.FontSize(font(base)) }

func sizeFraction() string { return strconv.Itoa(effectiveTextSize()) + "/12" }

func (a *App) textSizeRow() {
	value := func() string {
		if textSizeChoice() == 0 {
			return a.text("mobile.textSize.system")
		}
		return a.text("mobile.textSize.custom") + " " + sizeFraction()
	}
	ui.ButtonBase().Label(a.label("mobile.textSize.title")).Value(value).Style(settingsRow(), style.Pressed(style.Opacity(.6))).OnClick(func() {
		if w, ok := a.host.(*windows); ok && !a.tablet {
			w.openTypePage()
			return
		}
		a.textDetail.Set(true)
	}).Children(func() {
		ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Wrap(true), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(6)).Children(func() {
			settingsText(a.label("mobile.textSize.title"), inkColor)
			settingsText(value, dimColor)
		})
		icon(uikit.IconChevronRight, 18, dimColor).Style(style.NoShrink(true))
	})
}

func sizeDivider() {
	ui.Box().Style(style.Width(style.Fill), style.Height(.5), style.Background(barEdge))
}

func sizeCard(gap float32) ui.Element {
	return ui.Column().Style(style.Width(style.Fill), style.Padding(16), style.Gap(gap), style.Radius(20), style.Background(stepperColor))
}

func (a *App) textSizePage() {
	secondary := style.Of(settingsFont(15), style.TextColor(dimColor), style.Wrap(true), style.Width(style.Fill), style.PaddingX(12))
	ui.Column().Style(style.Width(style.Fill), style.PaddingX(20), style.PaddingTop(6), style.PaddingBottom(36), style.Gap(24)).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Align(pick(enlargedText(), style.Start, style.Center)), style.Gap(12), style.PaddingBottom(2)).Children(func() {
			iconButton(a.label("settings.title"), touch, func() { icon(uikit.IconChevronLeft, 24, inkColor) }, style.Background(stepperColor)).OnClick(func() {
				if w, ok := a.host.(*windows); ok && w.sizePageWindow != nil {
					w.sizePageWindow.Pop()
					return
				}
				a.textDetail.Set(false)
			})
			ui.Text(a.label("mobile.textSize.title")).Role(ui.RoleHeading).Style(settingsFont(17), style.FontWeight(style.Semibold), style.TextColor(inkColor), style.MinWidth(0), style.Wrap(true))
		})
		ui.Column().Style(style.Width(style.Fill), style.Gap(10)).Children(func() {
			sizeCard(16).Children(a.textSizeControls)
			ui.Text(func() string {
				level := sizeFraction()
				if textSizeChoice() != 0 {
					level = a.text("mobile.textSize.custom") + " · " + level
				}
				return level + "\n" + a.text("mobile.textSize.hint")
			}).Style(secondary)
		})
		ui.Column().Style(style.Width(style.Fill), style.Gap(8)).Children(func() {
			ui.Text(a.label("mobile.textSize.preview")).Role(ui.RoleHeading).Style(secondary)
			a.textSizePreview()
		})
	})
}

func (a *App) textSizeControls() {
	follows := func() bool { return textSizeChoice() == 0 }
	ui.ButtonBase().Role(ui.RoleSwitch).Checked(follows).Label(a.label("mobile.textSize.system")).Style(style.Width(style.Fill), style.MinHeight(touch), style.Gap(12), style.Align(style.Center), style.Justify(style.SpaceBetween)).OnClick(func() {
		if follows() {
			setTextSizeChoice(effectiveTextSize())
		} else {
			setTextSizeChoice(0)
		}
	}).Children(func() {
		settingsText(a.label("mobile.textSize.system"), inkColor)
		ui.Row().Style(style.Width(51), style.Height(31), style.NoShrink(true), style.Radius(16), style.Padding(2),
			style.Background(func() style.Color { return pick(follows(), inkColor, dimColor) }),
			style.Justify(func() style.Alignment { return pick(follows(), style.End, style.Start) }),
		).Children(func() {
			ui.Box().Style(style.Width(27), style.Height(27), style.Radius(14), style.Background(onInkColor))
		})
	})
	sizeDivider()
	step := func(key string, sign *ui.SVG, delta, limit int) {
		iconButton(a.label(key), touch, func() {
			uikit.SvgIcon(sign, 20).Style(style.TextColor(inkColor))
		}, style.Background(fieldColor), style.Disabled(style.Opacity(0.35))).Disabled(func() bool {
			return effectiveTextSize() == limit
		}).OnClick(func() { setTextSizeChoice(effectiveTextSize() + delta) })
	}
	ui.Row().Style(style.Width(style.Fill), style.Gap(12), style.Align(style.Center)).Children(func() {
		step("mobile.textSize.smaller", minusIcon, -1, 1)
		a.sizeTicks()
		step("mobile.textSize.larger", plusIcon, 1, 12)
	})
}

func (a *App) sizeTicks() {
	c := ui.Current()
	// One accessible adjustable control, not twelve tiny touch targets.
	ui.Row().Focusable().Role(ui.RoleSlider).Label(a.label("mobile.textSize.title")).Range(1, 12, func() float64 { return float64(effectiveTextSize()) }).Step(1).Value(sizeFraction).OnKey(func(k ui.KeyEvent) bool {
		switch k.Key {
		case ui.KeyLeft, ui.KeyDown:
			setTextSizeChoice(max(1, effectiveTextSize()-1))
		case ui.KeyRight, ui.KeyUp:
			setTextSizeChoice(effectiveTextSize() + 1)
		default:
			return false
		}
		return true
	}).Style(style.Grow(1), style.Height(touch), style.Align(style.Center), style.Justify(style.SpaceBetween)).Children(func() {
		for i := 1; i <= 12; i++ {
			active := i == effectiveTextSize()
			ui.Box().Style(style.Width(pick(active, 6, 3)), style.Height(pick(active, 24, 10)), style.Radius(3), style.Background(func() style.Color {
				if active {
					return inkColor
				}
				return pick(c.Preferences().HighContrast, dimColor, grabberColor)
			}))
		}
	})
}

var sampleCover = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 48 48"><rect width="48" height="48" fill="#243b70"/><circle cx="33" cy="16" r="8" fill="#f8bf60"/><path d="M0 40L14 23L23 34L30 26L48 45V48H0Z" fill="#cce1f6"/></svg>`))

func (a *App) textSizePreview() {
	sizeCard(18).Role(ui.RoleGroup).Label(func() string {
		return a.sentence(a.text("mobile.textSize.preview"), a.text("mobile.import.defaultLibrary"), a.text("mobile.import.add"), a.text("mobile.textSize.song"), a.text("mobile.textSize.artist"))
	}).Children(func() {
		ui.Row().AccessHidden(true).Style(style.Width(style.Fill), style.Wrap(true), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8)).Children(func() {
			title := ui.Text(a.label("mobile.import.defaultLibrary")).Style(settingsFont(28), style.FontWeight(style.Bold), style.TextColor(inkColor), style.Wrap(true), style.MaxWidth(style.Fill))
			if enlargedText() {
				title.Style(style.Width(style.Fill))
			}
			ui.Row().Style(style.MaxWidth(style.Fill), style.MinWidth(84), style.MinHeight(touch), style.PaddingX(15), style.PaddingY(8), style.Gap(5), style.Align(style.Center), style.Justify(style.Center), style.Radius(999), style.Background(fieldColor)).Children(func() {
				icon(uikit.IconPlus, 18, inkColor).Style(style.NoShrink(true))
				ui.Text(a.label("mobile.import.add")).Style(settingsFont(17), style.FontWeight(style.Semibold), style.TextColor(inkColor), style.Wrap(true), style.MinWidth(0))
			})
		})
		sizeDivider()
		ui.Row().AccessHidden(true).Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(12)).Children(func() {
			ui.Image(sampleCover).Style(style.Width(48), style.Height(48), style.NoShrink(true), style.Radius(8), style.Overflow(style.Clip))
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(4)).Children(func() {
				ui.Text(a.label("mobile.textSize.song")).Style(settingsFont(17), style.FontWeight(style.Semibold), style.TextColor(inkColor), style.Wrap(true), style.Width(style.Fill))
				ui.Text(a.label("mobile.textSize.artist")).Style(settingsFont(15), style.TextColor(dimColor), style.Wrap(true), style.Width(style.Fill))
			})
		})
	})
}

func (a *App) typeDetailWindow() {
	useColors()
	safe := ui.Current().SafeArea()
	ui.ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(panelColor), style.PaddingTop(func() float32 { return safe.Get().Top }), style.PaddingBottom(func() float32 { return safe.Get().Bottom })).Children(a.textSizePage)
}
