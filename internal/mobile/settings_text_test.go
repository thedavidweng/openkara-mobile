package mobile

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestTextSizeSettings(t *testing.T) {
	old := currentType.Peek()
	defer currentType.Set(old)
	applyTextSize(0)
	a := newApp(newStore(t), false, &fakeHost{})
	tester := ui.NewTester(a.settingsPage, 320, 568)
	defer tester.Close()
	click(t, tester, "Interface text size")
	if !tester.HasExactText("夜航") || !tester.HasExactText("海岸乐队") {
		t.Fatalf("preview: %q", tester.Texts())
	}
	click(t, tester, "Larger")
	if slider, ok := tester.AccessByRole(ui.RoleSlider, "Interface text size"); !ok || slider.Now != 5 || slider.Max != 12 || textSizeChoice() != 5 {
		t.Fatalf("after stepping: %+v", slider)
	}
	click(t, tester, "Settings")
	if a.textDetail.Peek() || textSizeChoice() != 5 {
		t.Fatal("back must retain the chosen size")
	}
	click(t, tester, "Interface text size")
	click(t, tester, "Follow system")
	if textSizeChoice() != 0 {
		t.Fatal("did not restore system size")
	}
}

func TestTextSizeControlsAtMaximum(t *testing.T) {
	old := currentType.Peek()
	defer currentType.Set(old)
	large := typography{choice: 12, effective: 12}
	for i := range large.metrics {
		large.metrics[i] = 53.0 / 17
	}
	currentType.Set(large)
	store := newStore(t)
	store.Services.I18n.SetLocale("zh-CN")
	store.Locale.Set("zh-CN")
	a := newApp(store, false, &fakeHost{})
	a.textDetail.Set(true)
	tester := ui.NewTester(a.settingsPage, 320, 480)
	defer tester.Close()
	for _, label := range []string{"调小", "调大"} {
		b, ok := tester.AccessByRole(ui.RoleButton, label)
		r := b.UnclippedBounds
		if !ok || r.X < 0 || r.X+r.W > 320 || r.Y+r.H > 480 || r.W < 44 || r.H < 44 {
			t.Errorf("%s bounds %+v, text %q", label, r, tester.Texts())
		}
	}
}
