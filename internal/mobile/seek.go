package mobile

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const seekStep = 5000 // ms

func clock(ms float64) string {
	seconds := int(ms) / 1000
	return fmt.Sprintf("%d:%02d", seconds/60, seconds%60)
}

func track(p *ui.Painter, r ui.Rect, part float64, color style.Color) {
	const thick, knob = 6, 14
	done := float32(min(max(part, 0), 1)) * r.W
	y := r.Y + r.H/2
	p.Fill(ui.Rect{X: r.X, Y: y - thick/2, W: r.W, H: thick}, chosenColor, thick/2)
	p.Fill(ui.Rect{X: r.X, Y: y - thick/2, W: done, H: thick}, color, thick/2)
	p.Fill(ui.Rect{X: r.X + min(max(done-knob/2, 0), r.W-knob), Y: y - knob/2, W: knob, H: knob}, color, knob/2)
}

// steps makes the arrow keys, which screen readers use too, move bar by step.
func steps(bar ui.Element, at *ui.Signal[float64], step float64, most func() float64) {
	bar.Step(step).OnKey(func(key ui.KeyEvent) bool {
		by := 0.0
		switch key.Key {
		case ui.KeyLeft, ui.KeyDown:
			by = -step
		case ui.KeyRight, ui.KeyUp:
			by = step
		}
		if by == 0 || key.Mods != 0 {
			return false
		}
		if next := min(max(at.Peek()+by, 0), most()); next != at.Peek() {
			at.Set(next)
			bar.SetChanged()
		}
		return true
	})
}

func (a *App) songID() string {
	if id := a.store.Playback.Get().SongID; id != nil {
		return *id
	}
	return ""
}

// seekBar shows how far the song is, over the whole width, with the times below
// it or at its sides. It moves the song once the finger lets go.
func (a *App) seekBar(below bool) {
	store := a.store
	at, held := ui.NewSignal(0.0), ui.NewSignal(false)
	length := func() float64 {
		if ms := store.Playback.Get().DurationMS; ms != nil {
			return float64(*ms)
		}
		return 0
	}
	from := "" // the song the finger went down on
	seeking := func() bool { return held.Get() && a.songID() == from }
	follow := func() {
		if now := float64(store.PlaybackPositionMS.Get()); !seeking() {
			at.Set(now)
		}
	}
	ui.Effect(follow)
	seek := func() { store.Seek(uint64(max(at.Peek(), 0))) }
	digits := func(ms func() float64) {
		ui.Text(func() string { return clock(ms()) }).AccessHidden(true).Style(style.FontSize(font(13)), style.FontFeatures("tnum"), style.TextColor(dimColor), style.SingleLine(true), style.NoShrink(true))
	}
	slider := func(width style.Attr) {
		bar := ui.SliderBase(at, 0, length)
		bar.Label(a.label("a11y.seekBar")).Value(func() string { return clock(at.Get()) + " / " + clock(length()) }).
			Style(width, style.MinWidth(0), style.Height(touch)).
			OnChange(func() {
				if held.Get() {
					follow()
				} else {
					seek()
				}
			}).
			OnPointer(func(ev ui.PointerEvent) {
				switch ev.Kind {
				case ui.PointerPress:
					from = a.songID()
					held.Set(true)
				case ui.PointerRelease:
					if seeking() {
						seek()
					}
					held.Set(false)
				case ui.PointerCancel:
					held.Set(false)
				}
			})
		steps(bar, at, seekStep, length)
		bar.Draw(func(p *ui.Painter, r ui.Rect) {
			part := 0.0
			if total := length(); total > 0 {
				part = at.Peek() / total
			}
			track(p, r, part, inkColor)
		})
		ui.Effect(func() {
			at.Get()
			length()
			bar.Repaint()
		})
	}
	if below || font(13) > 22 {
		ui.Column().Style(style.Width(style.Fill), style.NoShrink(true)).Children(func() {
			slider(style.Width(style.Fill))
			ui.Row().Style(style.Justify(style.SpaceBetween), style.MarginTop(-6)).Children(func() {
				digits(at.Get)
				digits(length)
			})
		})
		return
	}
	ui.Row().Style(style.Align(style.Center), style.Gap(12), style.NoShrink(true)).Children(func() {
		digits(at.Get)
		slider(style.Grow(1))
		digits(length)
	})
}
