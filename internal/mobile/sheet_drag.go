package mobile

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The phone lyrics panel is a native bottom sheet: a finger drags it down,
// and letting go either springs it back or dismisses it. The numbers come
// from the design's gesture spec (drag-spec.md, 2027-01-02).
const (
	// sheetGrabberHotZone is the height of the strip along the panel's top
	// that takes the drag. The visible grabber is 38x5 inside it, so a
	// finger need not land on the bar itself to start the drag.
	sheetGrabberHotZone = 44
	// sheetDismissFraction is how far down the panel must go, as a share of
	// its own height, for a slow drag to dismiss it.
	sheetDismissFraction = 0.25
	// sheetFlingDistance is how far a fast drag must go, in points, to
	// dismiss it even when it is short of the fraction.
	sheetFlingDistance = 40
	// sheetFlingVelocity is the speed, in points per second, that makes a
	// short drag a fling.
	sheetFlingVelocity = 400
	// sheetDismissDuration is how long the panel takes to leave the screen.
	sheetDismissDuration = 250 * time.Millisecond
	// sheetSpringDamping and sheetSpringResponse shape the bounce back.
	sheetSpringDamping  = 0.82
	sheetSpringResponse = 0.38
	// sheetReduceMotionDuration replaces the spring where the desktop asks
	// for less motion.
	sheetReduceMotionDuration = 150 * time.Millisecond
)

// sheetShouldDismiss reports whether the panel closes when the finger lets go,
// by how far it was pulled down and how fast it was going.
func sheetShouldDismiss(offset, panelHeight, velocity float32) bool {
	if panelHeight <= 0 {
		return false
	}
	if offset > panelHeight*sheetDismissFraction {
		return true
	}
	return velocity > sheetFlingVelocity && offset > sheetFlingDistance
}

// sheetSpring is the animation the panel springs back with.
//
// The spec's damping 0.82 and response 0.38 are SwiftUI's damping fraction
// and response. MyGo's spring takes a duration and a bounce, where the
// bounce gives the damping ratio as 1 - Bounce, so a damping fraction of
// 0.82 is a bounce of 0.18.
func sheetSpring() ui.Animation {
	return ui.Animation{Spring: ui.SpringOptions{
		Bounce:   1 - sheetSpringDamping,
		Duration: time.Duration(sheetSpringResponse * float64(time.Second)),
	}}
}

// sheetRest is the animation the panel moves back in where the desktop asks
// for less motion.
func sheetRest() ui.Animation {
	return ui.Animation{Duration: sheetReduceMotionDuration, Ease: ui.Linear}
}

// sheetGrabber lays out the strip along the top of a bottom sheet.
//
// It is not a control: it takes no focus, assistive technology does not
// announce it as draggable, and dismissing the panel stays the Done button's
// job. The visible bar is 38x5; the strip around it is 44 points high, so a
// finger need not land on the bar itself to start the drag.
func sheetGrabber() {
	ui.Box().Style(
		style.Height(sheetGrabberHotZone), style.Width(style.Fill), style.NoShrink(true),
		style.AlignSelf(style.Center),
	).Children(func() {
		ui.Box().Style(style.Size(style.Px(38), style.Px(5)), style.Radius(2.5), style.Background(grabberColor), style.AlignSelf(style.Center), style.NoShrink(true))
	})
}

// dragSheet belongs on the fixed panel, not its scrollable content. MyGo
// checks the inner scroller first and yields downward pans at its top.
func dragSheet(panel ui.Element, open *ui.Signal[bool]) {
	size, offset := panel.Size(), ui.NewSignal(ui.Point{})
	animation := sheetSpring()
	if ui.Current().Preferences().ReduceMotion {
		animation = sheetRest()
	}
	// Snap runs before OnDragEnd updates the open signal. Save the actual
	// displacement, not the projected throw or snapped destination.
	var pulled float32
	panel.Style(ui.Animate(&ui.Transition{
		Animation: ui.Animation{Duration: 200 * time.Millisecond}, Pose: true,
		// The panel leaves the screen over 250 ms, eased out, as the
		// design asks.
		ExitDuration: sheetDismissDuration,
	}),
		style.Enter(style.TranslatePercent(0, 100)), style.Exit(style.TranslatePercent(0, 100)),
	).Draggable(offset, ui.DraggableOptions{
		Axis: style.Vertical,
		// Only downward: the sheet never rubber-bands upward.
		Bounds:    &ui.Rect{H: 2000},
		Rigid:     true,
		Animation: animation,
		Snap: func(ui.Point) ui.Point {
			pulled = offset.Peek().Y
			if sheetShouldDismiss(pulled, size.Get().Height, 0) {
				return ui.Point{Y: size.Get().Height}
			}
			return ui.Point{}
		},
		OnDragEnd: func(velocity ui.Point) {
			if sheetShouldDismiss(pulled, size.Get().Height, velocity.Y) {
				open.Set(false)
			}
		},
	})
}
