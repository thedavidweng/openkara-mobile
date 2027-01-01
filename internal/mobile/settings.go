package mobile

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/thedavidweng/openkara/internal/config"
	"github.com/thedavidweng/openkara/internal/ui/uikit"
)

// license is this edition's, not the desktop app's, which the shared texts name.
const license = "PolyForm Shield 1.0.0"

// settingsButton makes button open the settings: a page on a phone, a panel
// beside the button on a tablet.
func (a *App) settingsButton(button ui.Element) {
	if !a.tablet {
		button.OnClick(a.host.openSettings)
		return
	}
	button.OnClick(func() {
		a.textDetail.Set(false)
		a.settings.Set(!a.settings.Peek())
	})
	window := ui.Current()
	margin := max(float32(44), window.SafeArea().Get().Top+8)
	ui.PopoverBase(button, a.settings, func(panel ui.Element) {
		panel.Label(a.label("settings.title")).Style(
			style.Width(540), style.MaxHeight(func() float32 { return min(640, max(1, window.Size().Get().Height-2*margin)) }), style.Overflow(style.Scroll), style.Radius(20), style.Background(panelColor), style.BorderWidth(1), style.BorderColor(barEdge),
			style.Shadow(style.BoxShadow{Y: 8, Blur: 32, Color: style.RGBA(0, 0, 0, 0.25)}),
		)
		a.settingsBody()
	}, ui.Placement{Side: ui.SideRight, Align: style.End, Offset: 12, EdgeMargin: margin})
}

func (a *App) settingsPage() {
	useColors()
	ui.ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(panelColor)).Children(a.settingsBody)
}

func (a *App) settingsBody() {
	ui.Dynamic(func() {
		if a.textDetail.Get() {
			a.textSizePage()
			return
		}
		a.settingsList()
	})
}

func (a *App) settingsList() {
	group := func(title string, rows func()) {
		ui.Column().Style(style.Width(style.Fill), style.Gap(8)).Children(func() {
			ui.Text(a.label(title)).Role(ui.RoleHeading).Style(settingsFont(13), style.Wrap(true), style.MaxWidth(style.Fill), style.FontWeight(style.Semibold), style.TextColor(dimColor), style.PaddingX(14))
			ui.Column().Style(style.Width(style.Fill), style.Radius(20), style.Background(stepperColor), style.Overflow(style.Clip)).Children(rows)
		})
	}
	ui.Column().Style(style.Width(style.Fill), style.Padding(20), style.Gap(24)).Children(func() {
		group("settings.appearance.label", func() {
			a.textSizeRow()
			sizeDivider()
			ui.Column().Role(ui.RoleRadioGroup).Label(a.label("settings.appearance.label")).FocusGroup(ui.Vertical).Style(style.Width(style.Fill)).Children(func() {
				for _, preference := range []config.ThemePreference{config.ThemeSystem, config.ThemeLight, config.ThemeDark} {
					a.appearanceRow(preference)
				}
			})
		})
		group("settings.language.label", a.languageRow)
		group("settings.about.label", func() {
			a.factRow("settings.about.version", a.host.version())
			a.factRow("settings.about.license", license)
		})
	})
}

func settingsRow() style.Attr {
	return style.Of(style.Width(style.Fill), style.MinHeight(48), style.PaddingX(14), style.PaddingY(9), style.Gap(12), style.Align(style.Center), style.Justify(style.SpaceBetween))
}

func settingsText[V ui.StringValue](text V, color style.Color) {
	ui.Text(text).Style(settingsFont(17), style.TextColor(color), style.Wrap(true), style.MinWidth(0), style.MaxWidth(style.Fill))
}

func (a *App) appearanceRow(preference config.ThemePreference) {
	key := "settings.appearance." + string(preference)
	chosen := func() bool { return a.store.ThemePreference.Get() == preference }
	ui.ButtonBase().Role(ui.RoleRadio).Label(a.label(key)).Checked(chosen).Style(settingsRow(), style.Pressed(style.Opacity(0.6))).OnClick(func() {
		a.store.ThemePreference.Set(preference)
		a.store.SaveConfig(a.store.T("settings.appearance.label"), func(c *config.AppConfig) { c.ThemePreference = &preference })
		a.host.setAppearance(preference)
	}).Children(func() {
		settingsText(a.label(key), inkColor)
		ui.Show(chosen, func() { icon(uikit.IconCheck, 18, inkColor).Style(style.NoShrink(true)) })
	})
}

func (a *App) languageRow() {
	names := map[string]string{}
	locales := a.store.Services.I18n.SupportedLocales()
	for _, locale := range locales {
		names[locale.Code] = locale.NativeName
	}
	chosen := ui.NewSignal(a.store.Locale.Peek())
	ui.Watch(a.store.Locale.Get, func(now, _ string) { chosen.Set(now) })
	list := ui.SelectBase(chosen)
	list.Trigger.Label(a.label("settings.language.label")).Value(func() string { return names[chosen.Get()] }).Style(settingsRow()).Children(func() {
		settingsText(func() string { return names[chosen.Get()] }, inkColor)
		icon(uikit.IconChevronDown, 18, dimColor).Style(style.NoShrink(true))
	})
	list.Trigger.OnChange(func() { a.host.setLanguage(chosen.Peek()) })
	list.Popup(func(panel ui.Element) {
		panel.Style(
			style.Width(260), style.MaxHeight(256), style.Overflow(style.Scroll), style.Radius(16), style.Background(barColor), style.BorderWidth(1), style.BorderColor(barEdge),
			style.Shadow(style.BoxShadow{Y: 8, Blur: 32, Color: style.RGBA(0, 0, 0, 0.25)}),
		)
		for _, locale := range locales {
			list.Item(locale.Code).Label(locale.NativeName).Style(settingsRow(), style.NoShrink(true), style.Focused(style.Background(fieldColor))).Children(func() {
				settingsText(locale.NativeName, inkColor)
				ui.Show(func() bool { return chosen.Get() == locale.Code }, func() { icon(uikit.IconCheck, 18, inkColor).Style(style.NoShrink(true)) })
			})
		}
	})
}

func (a *App) factRow(key, value string) {
	ui.Row().Label(func() string { return a.sentence(a.text(key), value) }).Role(ui.RoleGroup).Style(settingsRow(), style.Wrap(true), style.Gap(6)).Children(func() {
		settingsText(a.label(key), inkColor)
		settingsText(value, dimColor)
	})
}
