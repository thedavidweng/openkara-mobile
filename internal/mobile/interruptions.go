package mobile

import (
	"github.com/egoist/mygo/plugins/backgroundaudio"
	"github.com/egoist/mygo/ui"

	"github.com/thedavidweng/openkara/internal/ui/state"
)

// answerSystem pauses the song for calls, other apps and unplugged headphones.
// Only a song that a passing interruption paused plays again after it, unless
// someone played it meanwhile.
func answerSystem(store *state.Store, toggle func()) func(backgroundaudio.Event) {
	resume := false
	ui.Watch(func() bool { return store.Playback.Get().IsPlaying }, func(playing, _ bool) {
		if playing {
			resume = false
		}
	})
	return func(e backgroundaudio.Event) {
		playing := store.Playback.Peek().IsPlaying
		switch e.Kind {
		case backgroundaudio.Interrupted, backgroundaudio.FocusLostTransient, backgroundaudio.Duck:
			resume = resume || playing
			if playing {
				toggle()
			}
		case backgroundaudio.FocusLost, backgroundaudio.OutputRemoved:
			resume = false
			if playing {
				toggle()
			}
		case backgroundaudio.InterruptionEnded, backgroundaudio.FocusGained:
			allowed := e.ResumeAllowed || e.Kind == backgroundaudio.FocusGained
			if resume && allowed && !playing {
				toggle()
			}
			resume = false
		}
	}
}
