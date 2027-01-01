package mobile

import (
	"fmt"
	"math"
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/thedavidweng/openkara/internal/audio"
	"github.com/thedavidweng/openkara/internal/model"
	"github.com/thedavidweng/openkara/internal/ui/uikit"
)

const levelStep = 0.05

type stem struct {
	key   string
	color style.Color
	level func(*model.StemLevels) *float32
}

func stemsIn(mode model.StemMode) []stem {
	colors := uikit.AdaptiveTheme().Stem
	vocals := stem{"stems.vocals", colors.Vocals, func(l *model.StemLevels) *float32 { return &l.Vocals }}
	switch mode {
	case model.StemModeFour:
		return []stem{
			vocals,
			{"stems.drums", colors.Drums, func(l *model.StemLevels) *float32 { return &l.Drums }},
			{"stems.bass", colors.Bass, func(l *model.StemLevels) *float32 { return &l.Bass }},
			{"stems.other", colors.Instruments, func(l *model.StemLevels) *float32 { return &l.Other }},
		}
	case model.StemModeTwo:
		return []stem{vocals, {"stems.accompaniment", colors.Instruments, func(l *model.StemLevels) *float32 { return &l.Accompaniment }}}
	default:
		return nil
	}
}

func (a *App) stemMode() model.StemMode {
	switch playback := a.store.Playback.Get(); {
	case !playback.HasStems:
		return ""
	case playback.StemMode != nil && *playback.StemMode == model.StemModeFour:
		return model.StemModeFour
	default:
		return model.StemModeTwo
	}
}

func (a *App) soundButton(size float32, attrs ...style.Attr) ui.Element {
	return iconButton(a.label("mobile.sound"), size, func() {
		uikit.SvgIcon(soundIcon, 24).Style(style.TextColor(inkColor))
	}, attrs...)
}

func (a *App) soundPopover(button ui.Element, open *ui.Signal[bool]) {
	button.OnClick(func() { open.Set(!open.Peek()) })
	ui.PopoverBase(button, open, func(panel ui.Element) {
		panel.Label(a.label("mobile.sound")).Style(
			style.Width(360), style.MaxHeight(640), style.Overflow(style.Scroll), style.Padding(20), style.Gap(18), style.Radius(24),
			style.Background(panelColor), style.BorderWidth(1), style.BorderColor(barEdge),
			style.Shadow(style.BoxShadow{Y: 8, Blur: 32, Color: style.RGBA(0, 0, 0, 0.25)}),
		)
		a.soundTitle()
		a.soundBody()
	}, ui.Placement{Side: ui.SideBottom, Align: style.End, Offset: 8, EdgeMargin: 16})
}

// soundTitle takes the focus as the panel opens, for screen readers to start at.
func (a *App) soundTitle() {
	ui.Text(a.label("mobile.sound")).Role(ui.RoleHeading).TabStop(false).FocusRing(false).AutoFocus(ui.FocusOptions{NoRing: true}).
		Style(style.FontSize(font(22)), style.FontWeight(style.Bold), style.TextColor(inkColor), style.Wrap(true), style.MinWidth(0))
}

func (a *App) soundBody() {
	type look struct {
		mode   model.StemMode
		locale string // Names of another length may get their full size back.
	}
	ui.DynamicOn(func() look { return look{a.stemMode(), a.store.Locale.Get()} }, func(l look) {
		stems := stemsIn(l.mode)
		if len(stems) == 0 {
			return
		}
		ui.Column().Style(style.Width(style.Fill), style.Gap(6), style.NoShrink(true)).Children(func() {
			for i := range stems {
				a.stemRow(&stems[i])
			}
		})
	})
	store := a.store
	ui.Row().Style(style.Width(style.Fill), style.Gap(12), style.NoShrink(true), style.Wrap(true)).Children(func() {
		a.stepper("mobile.key", func() string {
			switch key := store.PitchSemitones.Get(); {
			case key > 0:
				return "+" + strconv.Itoa(int(key))
			case key < 0:
				return "\u2212" + strconv.Itoa(-int(key))
			default:
				return "0"
			}
		}, change{"player.lowerKey", func() bool { return store.PitchSemitones.Get() <= audio.MinPitchSemitones }, func() { a.changeKey(-1) }},
			change{"player.raiseKey", func() bool { return store.PitchSemitones.Get() >= audio.MaxPitchSemitones }, func() { a.changeKey(1) }})
		a.stepper("player.tempo", func() string { return fmt.Sprintf("%.2f×", store.TempoRatio.Get()) },
			change{"player.decreaseTempo", func() bool { return store.TempoRatio.Get() <= audio.MinTempoRate }, func() { a.changeTempo(-audio.TempoStep) }},
			change{"player.increaseTempo", func() bool { return store.TempoRatio.Get() >= audio.MaxTempoRate }, func() { a.changeTempo(audio.TempoStep) }})
	})
}

type change struct {
	key string
	end func() bool
	do  func()
}

func (a *App) stepper(title string, value func() string, less, more change) {
	button := func(c change, sign *ui.SVG) {
		iconButton(a.label(c.key), touch, func() { uikit.SvgIcon(sign, 20).Style(style.TextColor(inkColor)) },
			style.Width(48), style.Height(52), style.Radius(16), style.Disabled(style.Opacity(0.35))).Disabled(c.end).OnClick(c.do)
	}
	ui.Column().Role(ui.RoleGroup).Label(a.label(title)).Style(style.Grow(1), style.Basis(pick(font(18) > 18, style.Fill, style.Px(0))), style.MinWidth(0), style.Gap(8)).Children(func() {
		ui.Text(a.label(title)).AccessHidden(true).Style(style.FontSize(font(13)), style.TextColor(dimColor), style.Wrap(true))
		ui.Row().Style(style.Width(style.Fill), style.MinHeight(52), style.Radius(16), style.Background(stepperColor), style.Align(style.Center), style.Justify(style.SpaceBetween)).Children(func() {
			button(less, minusIcon)
			ui.Text(value).Role(ui.RoleStatus).Style(style.FontSize(font(18)), style.FontWeight(style.Semibold), style.FontFeatures("tnum"), style.TextColor(inkColor), style.SingleLine(true), style.MinWidth(0))
			button(more, plusIcon)
		})
	})
}

func (a *App) stemRow(s *stem) {
	name := a.label(s.key)
	at, held := ui.NewSignal(0.0), ui.NewSignal(false)
	from := "" // the song the finger went down on
	holding := func() bool { return held.Get() && a.songID() == from }
	follow := func() {
		levels := a.store.StemLevels.Get()
		if now := float64(*s.level(&levels)); !holding() {
			at.Set(now)
		}
	}
	ui.Effect(follow)
	muted := func() bool { return at.Get() <= silent }
	percent := func() string { return strconv.Itoa(int(math.Round(at.Get()*100))) + "%" }
	mute := func() {
		iconButton(func() string {
			key := pick(muted(), "stems.unmute", "stems.mute")
			a.store.Locale.Get()
			return a.store.T(key, map[string]any{"stem": name()})
		}, touch, func() {
			ui.Box().Style(
				style.Size(style.Px(16), style.Px(16)), style.Radius(8), style.BorderWidth(3), style.BorderColor(s.color),
				style.Background(func() style.Color { return pick(muted(), style.Transparent, s.color) }),
			)
		}, style.MarginLeft(-10)).OnClick(func() { a.mute(s) })
	}
	slider := func(width style.Attr) {
		bar := ui.SliderBase(at, 0, 1)
		bar.Label(name).Value(percent).Style(width, style.MinWidth(0), style.Height(touch)).
			OnChange(func() {
				if held.Get() && !holding() {
					follow() // The song changed under the finger.
					return
				}
				delete(a.unmuted, s.key)
				a.setLevel(s, func(float32) float32 { return float32(at.Peek()) })
			}).
			OnPointer(func(ev ui.PointerEvent) {
				switch ev.Kind {
				case ui.PointerPress:
					from = a.songID()
					held.Set(true)
				case ui.PointerRelease, ui.PointerCancel:
					held.Set(false)
				}
			})
		steps(bar, at, levelStep, func() float64 { return 1 })
		bar.Draw(func(p *ui.Painter, r ui.Rect) { track(p, r, at.Peek(), s.color) })
		ui.Effect(func() {
			at.Get()
			bar.Repaint()
		})
	}
	if font(16) > 16 {
		ui.Column().Style(style.Width(style.Fill), style.NoShrink(true)).Children(func() {
			ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(10)).Children(func() {
				mute()
				ui.Text(name).AccessHidden(true).Style(style.Grow(1), style.MinWidth(0), style.Wrap(true), style.FontSize(font(16)), style.FontWeight(style.Semibold), style.TextColor(inkColor))
				ui.Text(percent).AccessHidden(true).Style(style.NoShrink(true), style.FontSize(font(14)), style.FontFeatures("tnum"), style.TextColor(dimColor))
			})
			slider(style.Width(style.Fill))
		})
		return
	}
	ui.Row().Style(style.Width(style.Fill), style.Height(52), style.Align(style.Center), style.Gap(10), style.NoShrink(true)).Children(func() {
		mute()
		small := ui.NewSignal(false)
		label := ui.Text(name).AccessHidden(true).Style(
			style.Width(80), style.NoShrink(true), style.SingleLine(true), style.FontWeight(style.Semibold), style.TextColor(inkColor),
			style.FontSize(func() float32 { return font(pick(small.Get(), float32(13), 16)) }),
		)
		latch(label, small)

		slider(style.Grow(1))
		long := ui.NewSignal(false) // The word for muted has no room.
		value := ui.Text(func() string {
			if muted() && !long.Get() {
				return a.text("mobile.muted")
			}
			return percent()
		}).AccessHidden(true).Style(
			style.Width(44), style.NoShrink(true), style.SingleLine(true), style.TextAlign(style.End),
			style.FontSize(font(14)), style.FontFeatures("tnum"), style.TextColor(dimColor),
		)
		latch(value, long)
	})
}

// latch turns cut on once text has not fitted, for good: what it changes makes
// the text fit.
func latch(text ui.Element, cut *ui.Signal[bool]) {
	ui.Watch(text.Truncated().Get, func(now, _ bool) {
		if now {
			cut.Set(true)
		}
	})
}
