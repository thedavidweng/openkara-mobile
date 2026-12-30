package mobile

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func shade(dark, light string) style.Color {
	return style.LightDark(style.Hex(light), style.Hex(dark))
}

// shadeOut is a clear shade, for a gradient to end in without turning gray.
func shadeOut(darkR, darkG, darkB, lightR, lightG, lightB uint8) style.Color {
	return style.LightDark(style.RGBA(lightR, lightG, lightB, 0), style.RGBA(darkR, darkG, darkB, 0))
}

// The screens stress things by turning black and white around. They are darker
// than the desktop app, so they have colors of their own.
var (
	pageColor    = shade("#0b0b0d", "#ffffff")
	sidebarColor = shade("#161618", "#f6f7f9")
	fieldColor   = shade("#1d1d20", "#eceef2")
	barColor     = shade("#26262b", "#ffffff")
	barEdge      = shade("#36363d", "#dedfe5")
	playingColor = shade("#26262b", "#e2e5eb")
	tabsEdge     = shade("#2f2f34", "#dedfe5")
	chosenColor  = shade("#36363d", "#d5d8df")
	inkColor     = shade("#f5f5f7", "#1d1d1f")
	onInkColor   = shade("#18181b", "#ffffff")
	dimColor     = shade("#a0a0a7", "#5f636b")
	iconColor    = shade("#b4b4bb", "#5f636b")
	sideColor    = shade("#c4c4ca", "#45484f")
	panelColor   = shade("#1d1d20", "#f6f7f9")
	stepperColor = shade("#101012", "#ffffff")
	grabberColor = shade("#55555c", "#b9bcc4")
	barShadow    = style.BoxShadow{Y: 4, Blur: 16, Color: style.LightDark(style.RGBA(0, 0, 0, 0.08), style.RGBA(0, 0, 0, 0))}
	// cardTint turns the background of the shared lyrics into the card's.
	cardTint  = style.LightDark(style.RGBA(125, 135, 165, 0.10), style.RGBA(255, 255, 255, 0.02))
	cardColor = shade("#1a1a1d", "#f2f3f6")
)

// The fades are values that styles compare by their address.
var (
	pageFadeUp   ui.Gradient = ui.LinearGradient{From: pageColor, To: shadeOut(11, 11, 13, 255, 255, 255)}
	pageFadeDown ui.Gradient = ui.LinearGradient{From: pageColor, To: shadeOut(11, 11, 13, 255, 255, 255), Angle: 180}
	cardFadeUp   ui.Gradient = ui.LinearGradient{From: cardColor, To: shadeOut(26, 26, 29, 242, 243, 246)}
	cardFadeDown ui.Gradient = ui.LinearGradient{From: cardColor, To: shadeOut(26, 26, 29, 242, 243, 246), Angle: 180}
)

const pageBackground = "light-dark(#ffffff, #0b0b0d)"

// useColors gives the current window the colors of the page, which MyGo also
// draws under the system's bars.
func useColors() {
	light, dark := ui.LightTheme(), ui.DarkTheme()
	light.Background, dark.Background = style.Hex("#ffffff"), style.Hex("#0b0b0d")
	light.Text, dark.Text = style.Hex("#1d1d1f"), style.Hex("#f5f5f7")
	ui.Current().SetThemes(light, dark)
}
