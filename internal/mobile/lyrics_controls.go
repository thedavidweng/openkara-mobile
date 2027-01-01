package mobile

import (
	"context"
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/thedavidweng/openkara/internal/config"
	"github.com/thedavidweng/openkara/internal/model"
	"github.com/thedavidweng/openkara/internal/ui/stage"
	"github.com/thedavidweng/openkara/internal/ui/uikit"
)

func (a *App) lyricControls(follow func()) {
	scrolling := func() bool { return a.store.LyricsStyle.Get() == config.LyricsStyleScroll }
	ui.Column().Style(style.Width(style.Fill), style.NoShrink(true), style.Gap(18)).Children(func() {
		ui.Show(func() bool { return follow != nil && a.timedLyrics() && scrolling() }, func() {
			ui.ButtonBase().Label(a.label("lyrics.followPlaying")).Style(settingsRow(), style.Radius(14), style.Background(chosenColor), style.Pressed(style.Opacity(0.6))).OnClick(follow).Children(func() {
				ui.Text(a.label("lyrics.followPlaying")).Style(style.FontSize(font(16)), style.FontWeight(style.Semibold), style.TextColor(inkColor), style.Wrap(true), style.MinWidth(0))
			})
		})
		a.pronunciationSwitch()
		ui.Show(func() bool { return a.timedLyrics() && scrolling() }, a.lyricAlignment)
		ui.Show(a.timedLyrics, a.lyricStyles)
		ui.Show(a.timedLyrics, a.lyricOffset)
		a.lyricSize()
	})
}

func (a *App) timedLyrics() bool {
	doc := a.store.Lyrics.Get()
	return doc != nil && doc.Timing != model.LyricsTimingPlain
}

func (a *App) pronunciationSwitch() {
	on := a.store.LyricsRomanization.Get
	name := a.label("mobile.showPronunciation")
	ui.ButtonBase().Role(ui.RoleSwitch).Label(name).Checked(on).Style(settingsRow(), style.PaddingX(0)).OnClick(a.store.ToggleLyricsRomanization).Children(func() {
		ui.Text(name).Style(style.FontSize(font(16)), style.TextColor(inkColor), style.MinWidth(0), style.Wrap(true))
		ui.Row().Style(style.Width(48), style.Height(28), style.Padding(2), style.NoShrink(true), style.Radius(14), style.Background(func() style.Color { return pick(on(), inkColor, chosenColor) })).Children(func() {
			ui.Box().Style(style.Width(24), style.Height(24), style.Radius(12), style.Background(onInkColor), style.MarginLeft(func() float32 { return pick(on(), float32(20), 0) }))
		})
	})
}

func (a *App) lyricGroup(key string, rows func()) {
	ui.Column().Style(style.Width(style.Fill), style.Gap(8)).Children(func() {
		ui.Text(a.label(key)).AccessHidden(true).Style(style.FontSize(font(13)), style.TextColor(dimColor))
		rows()
	})
}

func (a *App) lyricAlignment() {
	const title = "mobile.lyricsAlignment"
	a.lyricGroup(title, func() {
		large := font(16) > 16
		ui.Row().Role(ui.RoleRadioGroup).Label(a.label(title)).FocusGroup(pick(large, ui.Vertical, ui.Horizontal)).Style(style.Width(style.Fill), style.Gap(8), style.Wrap(true)).Children(func() {
			for _, alignment := range []config.LyricsAlignment{config.LyricsAlignmentLeft, config.LyricsAlignmentCenter} {
				label := a.label(pick(alignment == config.LyricsAlignmentLeft, "mobile.lyricsAlignLeft", "mobile.lyricsAlignCenter"))
				selected := func() bool { return a.store.LyricsAlign.Get() == alignment }
				ui.ButtonBase().Role(ui.RoleRadio).Label(label).Checked(selected).Style(style.Grow(1), style.Basis(pick(large, style.Fill, style.Px(0))), style.MinWidth(0), style.MinHeight(touch), style.Radius(14), style.Justify(style.Center), style.Align(style.Center), style.Background(func() style.Color { return pick(selected(), inkColor, chosenColor) })).OnClick(func() {
					if !selected() {
						a.store.ToggleLyricsAlignment()
					}
				}).Children(func() {
					ui.Text(label).Style(style.FontSize(font(16)), style.FontWeight(style.Semibold), style.MinWidth(0), style.Wrap(true), style.TextColor(func() style.Color { return pick(selected(), onInkColor, inkColor) }))
				})
			}
		})
	})
}

func (a *App) lyricStyles() {
	const title = "lyrics.styleTooltip"
	a.lyricGroup(title, func() {
		ui.Column().Role(ui.RoleRadioGroup).Label(a.label(title)).FocusGroup(ui.Vertical).Style(style.Width(style.Fill), style.Gap(4)).Children(func() {
			for _, id := range config.LyricsStyles {
				label := a.label("lyrics.style_" + string(id))
				selected := func() bool { return a.store.LyricsStyle.Get() == id }
				ui.ButtonBase().Role(ui.RoleRadio).Label(label).Checked(selected).Style(settingsRow(), style.Radius(14), style.Background(func() style.Color { return pick(selected(), chosenColor, style.Transparent) }), style.Pressed(style.Opacity(0.6))).OnClick(func() {
					if !selected() {
						a.store.SetLyricsStyle(id)
					}
				}).Children(func() {
					ui.Text(label).Style(style.FontSize(font(16)), style.TextColor(inkColor), style.MinWidth(0), style.Wrap(true), style.FontWeight(func() style.Weight { return pick(selected(), style.Semibold, style.Regular) }))
					ui.Show(selected, func() { icon(uikit.IconCheck, 18, inkColor) })
				})
			}
		})
	})
}

func (a *App) lyricOffset() {
	a.lyricStep("lyrics.offsetLabel", a.offsetText, a.offsetAway, "lyrics.offsetResetShort", func() { a.shiftLyrics(-a.store.LyricsOffsetMs.Peek()) },
		change{"lyrics.offsetDecrease", nil, func() { a.shiftLyrics(-500) }},
		change{"lyrics.offsetIncrease", nil, func() { a.shiftLyrics(500) }})
}

func (a *App) lyricSize() {
	a.lyricStep("lyrics.sizeLabel", a.sizeText, func() bool { return a.fontStep() != 0 }, "lyrics.fontSizeResetShort", func() { stage.SetLyricsFontStep(a.store, 0) },
		change{"lyrics.fontSizeDecrease", func() bool { return a.fontStep() <= -2 }, func() { stage.AdjustLyricsFontStep(a.store, -1) }},
		change{"lyrics.fontSizeIncrease", func() bool { return a.fontStep() >= 2 }, func() { stage.AdjustLyricsFontStep(a.store, 1) }})
}

func (a *App) fontStep() int {
	_ = a.store.LyricsFontSize.Get()
	return int((a.store.LyricsFontSize.Peek() - 32) / 4)
}

func (a *App) sizeText() string {
	names := [...]string{"lyrics.fontSizeExtraSmall", "lyrics.fontSizeSmall", "lyrics.fontSizeMedium", "lyrics.fontSizeLarge", "lyrics.fontSizeExtraLarge"}
	return a.text(names[max(0, min(4, a.fontStep()+2))])
}

func (a *App) offsetAway() bool { return a.store.LyricsOffsetMs.Get() != 0 }

func (a *App) offsetText() string {
	ms := a.store.LyricsOffsetMs.Get()
	sign := "+"
	if ms < 0 {
		sign, ms = "-", -ms
	}
	return fmt.Sprintf("%s%.1fs", sign, float64(ms)/1000)
}

func (a *App) shiftLyrics(delta int64) {
	songID := a.songID()
	if songID == "" {
		if doc := a.store.Lyrics.Peek(); doc != nil {
			songID = doc.SongID
		}
	}
	value := a.store.LyricsOffsetMs.Peek() + delta
	a.store.LyricsOffsetMs.Set(value)
	if songID == "" || a.store.Services == nil || a.store.Services.Lyrics == nil {
		return
	}
	a.store.Run(a.text("lyrics.offsetLabel"), func(ctx context.Context) error {
		return a.store.Services.Lyrics.SetOffset(ctx, songID, value)
	})
}

func (a *App) lyricStep(title string, value func() string, resetShown func() bool, resetKey string, reset func(), less, more change) {
	button := func(c change, sign *ui.SVG) {
		b := iconButton(a.label(c.key), touch, func() { uikit.SvgIcon(sign, 20).Style(style.TextColor(inkColor)) }, style.Background(chosenColor), style.Disabled(style.Opacity(0.35))).OnClick(c.do)
		if c.end != nil {
			b.Disabled(c.end)
		}
	}
	ui.Row().Role(ui.RoleGroup).Label(a.label(title)).Style(style.Width(style.Fill), style.MinHeight(52), style.Align(style.Center), style.Wrap(true), style.Justify(style.Center)).Children(func() {
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Basis(pick(font(16) > 16, style.Fill, style.Px(0)))).Children(func() {
			ui.Text(a.label(title)).AccessHidden(true).Style(style.FontSize(font(16)), style.TextColor(inkColor), style.Wrap(true))
			ui.Show(resetShown, func() {
				ui.ButtonBase().Label(a.label(resetKey)).Style(style.MinHeight(touch), style.Align(style.Center), style.Pressed(style.Opacity(0.6))).OnClick(reset).Children(func() {
					ui.Text(a.label(resetKey)).Style(style.FontSize(font(15)), style.TextColor(inkColor))
				})
			})
		})
		button(less, minusIcon)
		ui.Text(value).Role(ui.RoleStatus).Style(style.Width(min(176, max(64, 4*font(16)))), style.Wrap(true), style.TextAlign(style.Center), style.FontSize(font(16)), style.FontFeatures("tnum"), style.FontWeight(style.Semibold), style.TextColor(inkColor))
		button(more, plusIcon)
	})
}
