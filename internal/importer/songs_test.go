package importer

import (
	"context"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"

	"github.com/thedavidweng/openkara/internal/config"
	"github.com/thedavidweng/openkara/internal/library"
)

func songsLibrary(t *testing.T) *library.Service {
	cfg, err := config.Open(filepath.Join(t.TempDir(), "config"))
	if err != nil {
		t.Fatal(err)
	}
	svc, err := library.NewService(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = svc.Close() })
	if _, err = svc.AddLocalLibrary(t.Context(), t.TempDir()); err != nil {
		t.Fatal(err)
	}
	return svc
}

func songsFile(t *testing.T, name, data string) string {
	b, err := hex.DecodeString(data)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

const (
	songsWAV  = "524946462800000057415645666d74201000000001000100401f0000803e000002001000646174610400000000000100"
	songsAIFF = "464f524d0000003241494646434f4d4d000000120001000000020010400bfa0000000000000053534e440000000c000000000000000000000001"
)

func TestSongsImport(t *testing.T) {
	svc := songsLibrary(t)
	wav := songsFile(t, "a.WAV", songsWAV)
	paths := []string{wav, songsFile(t, "copy.wav", songsWAV), "other.zip", songsFile(t, "bad.mp3", "0000"), "missing.wav", songsFile(t, "test.aif", songsAIFF)}
	var steps int
	r := ImportSongs(t.Context(), svc, paths, func(p SongsProgress) {
		steps++
		if p.Done != steps || p.Total != len(paths) || p.Path != paths[steps-1] || p.Imported+p.Skipped != steps {
			t.Fatal(p)
		}
	})
	if steps != len(paths) || len(r.Imported) != 2 || len(r.Skipped) != 4 || r.Canceled {
		t.Fatalf("%+v", r)
	}
	for i, reason := range []SongsReason{SongsDuplicate, SongsUnsupported, SongsInvalid, SongsUnreadable} {
		if r.Skipped[i].Reason != reason {
			t.Fatal(r.Skipped)
		}
	}
	again := ImportSongs(t.Context(), svc, []string{wav}, nil)
	if len(again.Skipped) != 1 || again.Skipped[0].Reason != SongsDuplicate {
		t.Fatal(again)
	}
}

func TestSongsSpaceAndCancellation(t *testing.T) {
	svc := songsLibrary(t)
	wav := songsFile(t, "test.wav", songsWAV)
	_, reason, err := songsImportOne(t.Context(), svc, wav, func(string) (uint64, error) { return 0, nil })
	if reason != SongsNoSpace {
		t.Fatal(reason, err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	r := ImportSongs(ctx, svc, []string{wav, wav}, func(SongsProgress) { cancel() })
	if !r.Canceled || len(r.Imported) != 1 || len(r.Skipped) != 0 {
		t.Fatal(r)
	}
}

func TestSongsSupported(t *testing.T) {
	for _, ext := range []string{"mp3", "m4a", "aac", "FLAC", "wav", "ogg", "aiff", "aif"} {
		if !SongsSupported("song." + ext) {
			t.Fatal(ext)
		}
	}
	for _, ext := range []string{"mp4", "wma", "opus", "zip", "lrc", "cdg", ""} {
		if SongsSupported("song." + ext) {
			t.Fatal(ext)
		}
	}
}
