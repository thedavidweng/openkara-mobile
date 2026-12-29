package mobile

import (
	"time"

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
	button.OnClick(func() { a.settings.Set(!a.settings.Peek()) })
	ui.PopoverBase(button, a.settings, func(panel ui.Element) {
		panel.Label(a.label("settings.title")).Style(
			style.Width(340), style.MaxHeight(640), style.Overflow(style.Scroll), style.Radius(20), style.Background(sidebarColor), style.BorderWidth(1), style.BorderColor(barEdge),
			style.Shadow(style.BoxShadow{Y: 8, Blur: 32, Color: style.RGBA(0, 0, 0, 0.25)}),
		)
		a.settingsBody()
	}, ui.Placement{Side: ui.SideRight, Align: style.End, Offset: 12, EdgeMargin: 16})
}

func (a *App) settingsPage() {
	useColors()
	ui.ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(pageColor)).Children(a.settingsBody)
}

func (a *App) settingsBody() {
	group := func(title string, rows func()) {
		ui.Column().Style(style.Width(style.Fill), style.Gap(8)).Children(func() {
			ui.Text(a.label(title)).Role(ui.RoleHeading).Style(style.FontSize(13), style.FontWeight(style.Semibold), style.TextColor(dimColor), style.PaddingX(14))
			ui.Column().Style(style.Width(style.Fill), style.Radius(14), style.Background(fieldColor), style.Overflow(style.Clip)).Children(rows)
		})
	}
	ui.Column().Style(style.Width(style.Fill), style.Padding(20), style.Gap(24)).Children(func() {
		group("settings.appearance.label", func() {
			ui.Column().Role(ui.RoleRadioGroup).Label(a.label("settings.appearance.label")).FocusGroup(ui.Vertical).Style(style.Width(style.Fill)).Children(func() {
				for _, preference := range []config.ThemePreference{config.ThemeSystem, config.ThemeLight, config.ThemeDark} {
					a.appearanceRow(preference)
				}
			})
		})
		group("settings.language.label", a.languageRow)
		group("phone.lyrics", a.romanizationRow)
		group("settings.about.label", func() {
			a.factRow("settings.about.version", a.host.version())
			a.factRow("settings.about.license", license)
		})
	})
}

func settingsRow() style.Attr {
	return style.Of(style.Width(style.Fill), style.MinHeight(48), style.PaddingX(14), style.Gap(12), style.Align(style.Center), style.Justify(style.SpaceBetween))
}

func settingsText[V ui.StringValue](text V, color style.Color) {
	ui.Text(text).Style(style.FontSize(16), style.TextColor(color), style.SingleLine(true), style.MinWidth(0))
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
		ui.Show(chosen, func() { icon(uikit.IconCheck, 18, inkColor) })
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
		icon(uikit.IconChevronDown, 18, dimColor)
	})
	list.Trigger.OnChange(func() { a.host.setLanguage(chosen.Peek()) })
	list.Popup(func(panel ui.Element) {
		panel.Style(
			style.MinWidth(260), style.MaxHeight(400), style.Overflow(style.Scroll), style.Radius(16), style.Background(barColor), style.BorderWidth(1), style.BorderColor(barEdge),
			style.Shadow(style.BoxShadow{Y: 8, Blur: 32, Color: style.RGBA(0, 0, 0, 0.25)}),
		)
		for _, locale := range locales {
			list.Item(locale.Code).Label(locale.NativeName).Style(settingsRow(), style.NoShrink(true), style.Focused(style.Background(fieldColor))).Children(func() {
				settingsText(locale.NativeName, inkColor)
				ui.Show(func() bool { return chosen.Get() == locale.Code }, func() { icon(uikit.IconCheck, 18, inkColor) })
			})
		}
	})
}

func (a *App) romanizationRow() {
	const label = "mobile.showPronunciation"
	on := a.store.LyricsRomanization
	ui.SwitchBase(on).Label(a.label(label)).Style(settingsRow(), style.PaddingY(8), style.Pressed(style.Opacity(0.6))).OnChange(func() {
		shown := on.Peek()
		a.store.SaveConfig(a.store.T(label), func(c *config.AppConfig) { c.LyricsRomanizationEnabled = &shown })
		a.store.MaybeGenerateRomanization()
	}).Children(func() {
		// Wraps: in some languages it is too long for a tablet's panel.
		ui.Text(a.label(label)).Style(style.FontSize(16), style.TextColor(inkColor), style.MinWidth(0))
		ui.Box().Style(
			style.Width(48), style.Height(28), style.Radius(14), style.Padding(2), style.NoShrink(true), style.Align(style.Start),
			style.Background(func() style.Color { return pick(on.Get(), inkColor, grabberColor) }),
		).Children(func() {
			ui.Box().Style(
				style.Size(style.Px(24), style.Px(24)), style.Radius(12), style.Background(func() style.Color { return pick(on.Get(), onInkColor, style.Hex("#ffffff")) }),
				style.MarginLeft(func() float32 { return pick(on.Get(), float32(20), 0) }),
				ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond}, Position: true}),
			)
		})
	})
}

func (a *App) factRow(key, value string) {
	ui.Row().Label(func() string { return a.sentence(a.text(key), value) }).Role(ui.RoleGroup).Style(settingsRow()).Children(func() {
		settingsText(a.label(key), inkColor)
		settingsText(value, dimColor)
	})
}
