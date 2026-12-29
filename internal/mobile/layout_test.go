package mobile

import "testing"

func TestLayoutFollowsTheWindowOfATablet(t *testing.T) {
	for _, test := range []struct {
		tablet bool
		width  float32
		want   Layout
	}{
		{true, 1376, Wide},
		{true, 1133, Wide},
		{true, 1000, Wide},
		{true, 999, Compact},
		{true, 744, Compact},
		{true, 700, Compact},
		{true, 699, Phone},
		{true, 375, Phone},
		{false, 402, Phone},
		{false, 874, Phone},
		{false, 1024, Phone},
	} {
		if got := LayoutFor(test.tablet, test.width); got != test.want {
			t.Errorf("LayoutFor(%v, %v) = %v, want %v", test.tablet, test.width, got, test.want)
		}
	}
}

func TestColumns(t *testing.T) {
	for _, test := range []struct {
		width float32
		want  [3]int
	}{
		{1133, [3]int{200, 433, 500}},
		{1000, [3]int{200, 382, 418}},
		{1376, [3]int{200, 460, 716}},
		{744, [3]int{72, 298, 374}},
		{402, [3]int{0, 402, 0}},
	} {
		sidebar, list, lyrics := LayoutFor(true, test.width).Columns(test.width)
		if got := [3]int{round(sidebar), round(list), round(lyrics)}; got != test.want {
			t.Errorf("columns of %v are %v, want %v", test.width, got, test.want)
		}
		if sidebar+list+lyrics != test.width {
			t.Errorf("columns of %v fill %v", test.width, sidebar+list+lyrics)
		}
	}
}

func round(v float32) int { return int(v + 0.5) }
