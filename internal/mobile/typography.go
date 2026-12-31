package mobile

import (
	"runtime"

	"github.com/egoist/mygo/ui"

	"github.com/thedavidweng/openkara/mobile/internal/typeprefs"
)

type typography struct {
	choice, effective int
	metrics           typeprefs.Metrics
}

var (
	currentType  = ui.NewSignal(typography{effective: 4})
	textSizes    = typeprefs.Preferences{System: 4}
	saveTextSize func(int)
)

func followTextSize() {
	if runtime.GOOS != "ios" {
		return
	}
	first := true
	saveTextSize = typeprefs.Watch(func(p typeprefs.Preferences) {
		textSizes = p
		choice := currentType.Peek().choice
		if first && choice == 0 && p.Choice >= 0 && p.Choice <= len(textSizes.Scales) {
			choice = p.Choice
		}
		first = false
		applyTextSize(choice)
	})
}

func applyTextSize(choice int) {
	effective := choice
	if effective == 0 {
		effective = textSizes.System
	}
	if effective < 1 || effective > len(textSizes.Scales) {
		effective = 4
	}
	var metrics typeprefs.Metrics
	if effective != 4 {
		metrics = textSizes.Scales[effective-1]
	}
	currentType.Set(typography{choice, effective, metrics})
}

func effectiveTextSize() int    { return currentType.Get().effective }
func font(base float32) float32 { return currentType.Peek().metrics.Scale(base) }
func textSizeChoice() int       { return currentType.Get().choice }
func setTextSizeChoice(index int) {
	if index < 0 || index > len(textSizes.Scales) || currentType.Peek().choice == index {
		return
	}
	applyTextSize(index)
	if saveTextSize != nil {
		saveTextSize(index)
	}
}
