package mobile

import (
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/backgroundaudio"

	core "github.com/thedavidweng/openkara/internal/app"
	"github.com/thedavidweng/openkara/internal/desktop"
)

func TestSystemPausesAndResumesTheSong(t *testing.T) {
	const (
		tap         = backgroundaudio.EventKind("the user taps play or pause")
		interrupted = backgroundaudio.Interrupted
		ended       = backgroundaudio.InterruptionEnded
		unplugged   = backgroundaudio.OutputRemoved
		briefly     = backgroundaudio.FocusLostTransient
		duck        = backgroundaudio.Duck
		lost        = backgroundaudio.FocusLost
		gained      = backgroundaudio.FocusGained
	)
	for name, test := range map[string]struct {
		events        []backgroundaudio.EventKind
		resumeAllowed bool
		plays         bool
	}{
		"call":                              {[]backgroundaudio.EventKind{interrupted}, false, false},
		"call ended":                        {[]backgroundaudio.EventKind{interrupted, ended}, true, true},
		"call ended, not to resume":         {[]backgroundaudio.EventKind{interrupted, ended}, false, false},
		"call while paused":                 {[]backgroundaudio.EventKind{tap, interrupted, ended}, true, false},
		"played and paused during the call": {[]backgroundaudio.EventKind{interrupted, tap, tap, ended}, true, false},
		"two calls at once":                 {[]backgroundaudio.EventKind{interrupted, interrupted, ended}, true, true},
		"unplugged":                         {[]backgroundaudio.EventKind{unplugged}, false, false},
		"call ended after unplugging":       {[]backgroundaudio.EventKind{unplugged, interrupted, ended}, true, false},
		"unplugged during the call":         {[]backgroundaudio.EventKind{interrupted, unplugged, ended}, true, false},
		"plugged in":                        {[]backgroundaudio.EventKind{backgroundaudio.OutputChanged}, false, true},
		"focus lost briefly":                {[]backgroundaudio.EventKind{briefly, gained}, false, true},
		"navigation speaks":                 {[]backgroundaudio.EventKind{duck}, false, false},
		"navigation spoke":                  {[]backgroundaudio.EventKind{duck, gained}, false, true},
		"focus lost for good":               {[]backgroundaudio.EventKind{briefly, lost, gained}, false, false},
	} {
		t.Run(name, func(t *testing.T) {
			store := newStore(t)
			sing(store, &songs(1)[0])
			toggle := func() {
				now := store.Playback.Peek()
				now.IsPlaying = !now.IsPlaying
				store.Playback.Set(now)
			}
			answer := answerSystem(store, toggle)
			for _, kind := range test.events {
				if kind == tap {
					toggle()
					continue
				}
				answer(backgroundaudio.Event{Kind: kind, ResumeAllowed: test.resumeAllowed && kind == ended})
			}
			if plays := store.Playback.Peek().IsPlaying; plays != test.plays {
				t.Errorf("the song plays: %v, want %v", plays, test.plays)
			}
		})
	}
}

// The shared app publishes the song, so that this one must not do it again.
func TestLockScreenShowsTheSong(t *testing.T) {
	defer mygo.NowPlaying.Clear()
	store := desktop.NewApp(&core.Runtime{Services: newStore(t).Services}, func(func()) {}).Store
	sing(store, &songs(1)[0])
	info, ok := mygo.NowPlaying.Info()
	if !ok || info.Title != "Song 0" || info.Artist != "Singer" || info.State != mygo.PlaybackPlaying {
		t.Errorf("the lock screen shows %v, %+v", ok, info)
	}
	if want := mygo.MediaPlay | mygo.MediaPause | mygo.MediaNext | mygo.MediaPrevious; info.Commands&want != want {
		t.Errorf("the lock screen offers %b, want %b", info.Commands, want)
	}
	now := store.Playback.Peek()
	now.IsPlaying, now.PositionMS = false, 5000
	store.Playback.Set(now)
	if info, _ := mygo.NowPlaying.Info(); info.State != mygo.PlaybackPaused || info.Position != 5*time.Second {
		t.Errorf("paused, the lock screen shows %+v", info)
	}
}
