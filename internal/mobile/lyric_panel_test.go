package mobile

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestPhoneLyricsPanelFollowsOrientation(t *testing.T) {
	store, _, tester := singPageFor(t, "")
	if _, ok := tester.AccessByRole(ui.RoleButton, "Increase lyrics size"); ok {
		t.Fatal("floating controls are still exposed")
	}
	click(t, tester, "Lyrics controls")
	for _, dimensions := range [][2]float32{{390, 844}, {844, 390}, {320, 568}, {390, 844}} {
		width, height := dimensions[0], dimensions[1]
		tester.Resize(width, height)
		tester.Advance(time.Second)
		done, ok := tester.AccessByRole(ui.RoleButton, "Done")
		if !ok || done.Bounds.W < 44 || done.Bounds.H < 44 || done.Bounds.X+done.Bounds.W > width || done.Bounds.Y+done.Bounds.H > height {
			t.Fatalf("panel at %v has Done at %+v", dimensions, done)
		}
		if width > height && done.Bounds.X < width/2 || width < height && done.Bounds.Y < height*0.35 {
			t.Fatalf("panel on wrong edge at %v: %v", dimensions, done.Bounds)
		}
	}
	click(t, tester, "Done")
	store.Lyrics.Set(nil)
	tester.Advance(time.Second)
	if _, ok := tester.AccessByRole(ui.RoleButton, "Lyrics controls"); ok {
		t.Error("lyrics controls remain without lyrics")
	}
}
