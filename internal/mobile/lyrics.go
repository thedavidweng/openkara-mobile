package mobile

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/thedavidweng/openkara/internal/ui/stage"
)

// lyrics shows the shared lyrics on what is behind them, in the sizes of l. They
// keep the room of stageMargin at their sides themselves.
func (a *App) lyrics(l Layout) {
	sizes := stage.LyricsSizes{Line: 28, Current: 42, CurrentLong: 34, NarrowBelow: 384}
	switch l {
	case Wide:
		sizes = stage.LyricsSizes{Line: 26, Current: 50, CurrentLong: 40}
	case Compact:
		sizes = stage.LyricsSizes{Line: 24, Current: 40, CurrentLong: 32}
	}
	sizes.Bold, sizes.RomanCurrentOnly = true, true
	sizes.RomanSize, sizes.RomanGap, sizes.RomanColor = 17, 8, iconColor
	options := stage.StageOptions{
		Lyrics: sizes, Transparent: true, SideInset: stageMargin, NoToolbar: true, ReturnAfter: 4 * time.Second, MobileText: true,
	}
	// They say some things once, as they are made.
	ui.DynamicOn(a.store.Locale.Get, func(string) { stage.PlaybackStageWith(a.store, nil, options) })
}
