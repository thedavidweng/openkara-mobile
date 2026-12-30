//go:build sample && drivesample

package mobile

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	core "github.com/thedavidweng/openkara/internal/app"
	"github.com/thedavidweng/openkara/internal/audio"
	"github.com/thedavidweng/openkara/mobile/internal/drive"
)

func TestDriveFixtureOnDemandPlayback(t *testing.T) {
	f := fixture{files: os.DirFS("../../sample/library")}
	data := t.TempDir()
	dir := filepath.Join(data, "library")
	ctx := t.Context()
	if err := f.Open(ctx, "instrumental", dir); err != nil {
		t.Fatal(err)
	}
	if err := snapshotLyrics(ctx, dir); err != nil {
		t.Fatal(err)
	}
	factory, _ := audio.NewHeadlessPlayerFactory()
	rt, err := core.NewRuntime(ctx, core.RuntimeOptions{AppDataDir: data, LibraryRoot: dir, PlayerFactory: factory})
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close()
	songs, err := rt.Services.Library.ListSongs(ctx)
	if err != nil || len(songs) == 0 {
		t.Fatalf("list: %v", err)
	}
	id := songs[0].Hash
	for _, folder := range []string{"stems", "media"} {
		if files, err := os.ReadDir(filepath.Join(dir, folder)); err != nil || len(files) != 0 {
			t.Fatalf("unexpected download: %v", err)
		}
	}
	if err = f.Prepare(ctx, "subway", dir, id); !errors.Is(err, drive.ErrOffline) {
		t.Fatal(err)
	}
	if err = f.Prepare(ctx, "subway", dir, id); err != nil {
		t.Fatal(err)
	}
	playback, err := rt.Services.Audio.Load(ctx, id, 0, true)
	if err != nil || !playback.HasStems {
		t.Fatalf("stems=%v err=%v", playback.HasStems, err)
	}
	lyrics, err := rt.Services.Lyrics.Lyrics(ctx, id, nil)
	if err != nil || len(lyrics.Lines) != 0 || lyrics.SongID != id {
		t.Fatalf("missing lyrics: %v", err)
	}
}
