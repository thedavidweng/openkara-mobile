package mobile

import (
	"context"
	"math"
	"sync/atomic"

	"github.com/thedavidweng/openkara/internal/audio"
	"github.com/thedavidweng/openkara/internal/model"
	"github.com/thedavidweng/openkara/internal/ui/state"
)

const silent = 0.001 // as on the desktop

type wish[T any] struct {
	song  string
	value T
}

// wishes hold the last value asked for while the engine still sets an earlier
// one, so that a slider cannot flood it, nor an older value come last.
type wishes[T any] struct{ wanted atomic.Pointer[wish[T]] }

func (w *wishes[T]) or(song string, now T) T {
	if wanted := w.wanted.Load(); wanted != nil && wanted.song == song {
		return wanted.value
	}
	return now
}

// ask sets value for song, and for no song that comes after it.
func (w *wishes[T]) ask(store *state.Store, action, song string, value T, set func(*audio.Engine, context.Context, T) (model.PlaybackSnapshot, error)) {
	engine := store.Services.Audio
	if w.wanted.Swap(&wish[T]{song, value}) != nil {
		return
	}
	store.RunPlayback(action, func(ctx context.Context) (model.PlaybackSnapshot, error) {
		for {
			wanted := w.wanted.Load()
			snapshot, err := engine.Snapshot(ctx)
			if err == nil && snapshot.SongID != nil && *snapshot.SongID == wanted.song {
				snapshot, err = set(engine, ctx, wanted.value)
			}
			if w.wanted.CompareAndSwap(wanted, nil) {
				return snapshot, err
			}
		}
	})
}

func (a *App) mixes() bool { return a.store.Services != nil && a.store.Services.Audio != nil }

// setLevel changes the level of one stem. The store shows it at once, and again
// as the engine has set it.
func (a *App) setLevel(s *stem, change func(now float32) float32) {
	if !a.mixes() {
		return
	}
	song := a.songID()
	levels := a.levels.or(song, a.store.StemLevels.Peek())
	level := s.level(&levels)
	*level = change(*level)
	a.store.StemLevels.Set(levels)
	a.levels.ask(a.store, a.text("mobile.sound"), song, levels, (*audio.Engine).SetStemLevels)
}

func (a *App) mute(s *stem) {
	a.setLevel(s, func(now float32) float32 {
		if now > silent {
			a.unmuted[s.key] = now
			return 0
		}
		before, ok := a.unmuted[s.key]
		delete(a.unmuted, s.key)
		return pick(ok, before, 1)
	})
}

func (a *App) changeKey(by int8) {
	if !a.mixes() {
		return
	}
	song := a.songID()
	key := audio.ClampSemitones(a.pitch.or(song, a.store.PitchSemitones.Peek()) + by)
	a.store.PitchSemitones.Set(key)
	a.pitch.ask(a.store, a.text("mobile.key"), song, key, (*audio.Engine).SetPitchSemitones)
}

func (a *App) changeTempo(by float32) {
	if !a.mixes() {
		return
	}
	song := a.songID()
	exact := float64(a.tempo.or(song, a.store.TempoRatio.Peek()) + by)
	tempo := audio.ClampTempo(float32(math.Round(exact*100) / 100))
	a.store.TempoRatio.Set(tempo)
	a.tempo.ask(a.store, a.text("player.tempo"), song, tempo, (*audio.Engine).SetTempoRate)
}
