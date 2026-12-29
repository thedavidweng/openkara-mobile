//go:build sample

package main

import (
	"path/filepath"
	"testing"

	"github.com/thedavidweng/openkara/internal/audio"

	core "github.com/thedavidweng/openkara/internal/app"
)

func TestSampleSongsPlayWithStems(t *testing.T) {
	data := t.TempDir()
	root := filepath.Join(data, "library")
	if err := installSample(root); err != nil {
		t.Fatal(err)
	}
	factory, _ := audio.NewHeadlessPlayerFactory() // The second result lists the players, not an error.
	runtime, err := core.NewRuntime(t.Context(), core.RuntimeOptions{AppDataDir: data, LibraryRoot: root, PlayerFactory: factory})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = runtime.Close() }()
	songs, err := runtime.Services.Library.ListSongs(t.Context())
	if err != nil || len(songs) == 0 {
		t.Fatalf("%d songs, %v", len(songs), err)
	}
	for i := range songs {
		snapshot, err := runtime.Services.Audio.Load(t.Context(), songs[i].Hash, 0, true)
		if err != nil || !snapshot.HasStems {
			t.Errorf("%s: stems %v, %v", *songs[i].Title, snapshot.HasStems, err)
		}
	}
}
