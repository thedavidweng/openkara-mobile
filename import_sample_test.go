//go:build sample

package main

import (
	"path/filepath"
	"testing"

	core "github.com/thedavidweng/openkara/internal/app"
	"github.com/thedavidweng/openkara/internal/audio"
	"github.com/thedavidweng/openkara/mobile/internal/importer"
)

func TestCopiedLibraryPlaysOffline(t *testing.T) {
	data := t.TempDir()
	src := filepath.Join(t.TempDir(), "Desktop")
	if err := installSample(src); err != nil {
		t.Fatal(err)
	}
	factory, _ := audio.NewHeadlessPlayerFactory()
	ctx := t.Context()
	rt, err := core.NewRuntime(ctx, core.RuntimeOptions{AppDataDir: data, LibraryRoot: filepath.Join(data, "library"), PlayerFactory: factory})
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close()
	copyLib, n, err := importer.ImportFolder(ctx, rt.Services.Config, src, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := rt.Services.Library.SelectLibrary(ctx, &copyLib.ID); err != nil {
		t.Fatal(err)
	}
	songs, err := rt.Services.Library.ListSongs(ctx)
	if err != nil || len(songs) != n || n == 0 {
		t.Fatal(n, len(songs), err)
	}
	for i := range songs {
		snapshot, err := rt.Services.Audio.Load(ctx, songs[i].Hash, 0, true)
		if err != nil || !snapshot.HasStems {
			t.Fatal(i, err)
		}
	}
}
