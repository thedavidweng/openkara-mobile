package mobile

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// The lyrics panel is a native bottom sheet: a finger drags it down, and
// letting go either springs it back or dismisses it. The thresholds come
// from the design's gesture spec: a slow drag under a quarter of the panel
// springs back, a drag over a quarter dismisses, and a fast drag over 40
// points dismisses however short it is.

func TestSheetShouldDismiss(t *testing.T) {
	cases := []struct {
		name                     string
		offset, height, velocity float32
		want                     bool
	}{
		{"a tap is not a drag", 0, 400, 0, false},
		{"a slow drag under a quarter springs back", 80, 400, 10, false},
		{"a slow drag over a quarter dismisses", 120, 400, 10, true},
		{"exactly a quarter does not dismiss", 100, 400, 10, false},
		{"a fast short drag dismisses", 60, 400, 900, true},
		{"a fast drag under 40 points springs back", 30, 400, 900, false},
		{"a fast drag of 40 points dismisses", 41, 400, 900, true},
		{"an upward drag never dismisses", 0, 400, -900, false},
		{"a panel of no height cannot be measured", 200, 0, 900, false},
	}
	for _, c := range cases {
		if got := sheetShouldDismiss(c.offset, c.height, c.velocity); got != c.want {
			t.Errorf("%s: dismissed %v, want %v", c.name, got, c.want)
		}
	}
}

// A slow drag that does not reach a quarter of the panel springs back and
// leaves the panel open.
func TestPhoneLyricsPanelSpringsBackFromASlowDrag(t *testing.T) {
	_, _, tester := singPageFor(t, "")
	click(t, tester, "Lyrics controls")
	done, ok := tester.AccessByRole(ui.RoleButton, "Done")
	if !ok {
		t.Fatal("the lyrics panel did not open")
	}
	// Drag the panel's top down by a tenth of it, well short of a quarter.
	from := ui.Point{X: done.Bounds.X + done.Bounds.W/2, Y: done.Bounds.Y - 24}
	tester.Drag(from, ui.Point{X: from.X, Y: from.Y + 40})
	tester.Advance(time.Second)
	if _, ok := tester.AccessByRole(ui.RoleButton, "Done"); !ok {
		t.Fatal("the panel closed on a slow drag that should spring back")
	}
}

// A drag over a quarter of the panel dismisses it.
func TestPhoneLyricsPanelDismissesOnALongDrag(t *testing.T) {
	_, _, tester := singPageFor(t, "")
	click(t, tester, "Lyrics controls")
	done, ok := tester.AccessByRole(ui.RoleButton, "Done")
	if !ok {
		t.Fatal("the lyrics panel did not open")
	}
	from := ui.Point{X: done.Bounds.X + done.Bounds.W/2, Y: done.Bounds.Y - 24}
	tester.Drag(from, ui.Point{X: from.X, Y: from.Y + 260})
	tester.Advance(time.Second)
	if _, ok := tester.AccessByRole(ui.RoleButton, "Done"); ok {
		t.Fatal("the panel stayed open after a drag past a quarter of its height")
	}
}
