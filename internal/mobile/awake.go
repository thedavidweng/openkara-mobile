package mobile

import (
	"github.com/egoist/mygo/ui"

	"github.com/thedavidweng/openkara/internal/ui/state"
)

// stayAwake keeps the screen on while a song plays and the app is in front. It
// holds what keep gives once at most, as MyGo does not count.
func stayAwake(store *state.Store, front *ui.Signal[bool], keep func() (release func())) {
	var release func()
	ui.Watch(func() bool { return front.Get() && store.Playback.Get().IsPlaying }, func(on, _ bool) {
		if release != nil {
			release()
			release = nil
		}
		if on {
			release = keep()
		}
	})
}
