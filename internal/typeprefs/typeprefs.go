// Package typeprefs reads Dynamic Type curves and stores the app's size choice.
package typeprefs

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/egoist/mygo"
)

// Metrics holds the factors for caption2 through largeTitle at one category.
type Metrics [10]float32

func (m Metrics) Scale(base float32) float32 {
	role := 0
	for _, threshold := range [...]float32{12, 13, 15, 16, 17, 20, 22, 28, 34} {
		if base < threshold {
			break
		}
		role++
	}
	if m[role] <= 0 {
		return base
	}
	return base * m[role]
}

// Preferences indexes categories from 1 (XS) through 12 (AX5). Choice 0 follows System.
type Preferences struct {
	Choice int
	System int
	Scales [12]Metrics
}

// Watch subscribes once for the lifetime of the app. Serial writes keep the
// last tap authoritative even when several choices arrive in quick succession.
func Watch(update func(Preferences)) func(int) {
	plugin := mygo.Native("typeprefs")
	plugin.On("metrics", func(data []byte) {
		var prefs Preferences
		if err := json.Unmarshal(data, &prefs); err != nil {
			slog.Error("read text sizes", "err", err)
			return
		}
		update(prefs)
	})
	writes := make(chan int, 16)
	go func() {
		ctx := context.Background()
		if err := plugin.Call(ctx, "watch", nil, nil); err != nil {
			slog.Error("watch text sizes", "err", err)
		}
		for choice := range writes {
			if err := plugin.Call(ctx, "save", map[string]int{"choice": choice}, nil); err != nil {
				slog.Error("save text size", "err", err)
			}
		}
	}()
	return func(choice int) { writes <- choice }
}
