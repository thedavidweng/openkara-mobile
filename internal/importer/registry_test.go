package importer

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/thedavidweng/openkara/internal/config"
	"github.com/thedavidweng/openkara/internal/library"
	"github.com/thedavidweng/openkara/internal/model"
)

func TestMoveContainer(t *testing.T) {
	ctx := t.Context()
	parent := t.TempDir()
	data := filepath.Join(parent, "old")
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	check(os.MkdirAll(data, 0o700))
	_, err := Prepare(ctx, data)
	check(err)
	cfg, err := config.Open(data)
	check(err)
	svc, err := library.NewService(cfg)
	check(err)
	check(svc.OpenActive())
	wav := filepath.Join(parent, "test.wav")
	raw := append([]byte("RIFF\x24\x04\x00\x00WAVEfmt \x10\x00\x00\x00\x01\x00\x01\x00\x40\x1f\x00\x00\x80\x3e\x00\x00\x02\x00\x10\x00data\x00\x04\x00\x00"), make([]byte, 1024)...)
	check(os.WriteFile(wav, raw, 0o600))
	res, err := svc.ImportSongs(ctx, []string{wav}, model.ImportSongsOptions{})
	check(err)
	if len(res.Imported) != 1 {
		t.Fatal(res.Failed)
	}
	check(svc.Close())
	before := cfg.Config()
	src := filepath.Join(data, "library")
	first, _, err := ImportFolder(ctx, cfg, src, nil)
	check(err)
	second, _, err := ImportFolder(ctx, cfg, src, nil)
	check(err)
	after := cfg.Config()
	if *before.ActiveLibraryID != *after.ActiveLibraryID || first.ID == second.ID || first.DisplayName == second.DisplayName {
		t.Fatal(after.Libraries)
	}
	_, err = svc.SelectLibrary(ctx, &second.ID)
	check(err)
	pending := filepath.Join(data, copies, "copy-partial")
	check(os.MkdirAll(pending, 0o700))
	check(os.WriteFile(filepath.Join(pending, ".pending"), nil, 0o600))
	moved := filepath.Join(parent, "new")
	check(os.Rename(data, moved))
	interrupted, err := Prepare(ctx, moved)
	check(err)
	if !interrupted {
		t.Fatal("missed interruption")
	}
	again, err := Prepare(ctx, moved)
	check(err)
	if again {
		t.Fatal("duplicate interruption")
	}
	cfg, err = config.Open(moved)
	check(err)
	c := cfg.Config()
	if len(c.Libraries) != 3 || *c.ActiveLibraryID != second.ID {
		t.Fatal(c.Libraries)
	}
	svc, err = library.NewService(cfg)
	check(err)
	defer svc.Close()
	for i := range c.Libraries {
		_, err = svc.SelectLibrary(ctx, &c.Libraries[i].ID)
		check(err)
		check(svc.OpenActive())
		songs, err := svc.ListSongs(ctx)
		check(err)
		if len(songs) != 1 || songs[0].FilePath == nil {
			t.Fatal("missing song")
		}
		b, err := os.ReadFile(filepath.Join(c.Libraries[i].RootPath, *songs[0].FilePath))
		check(err)
		if !bytes.Equal(raw, b) {
			t.Fatal("changed media")
		}
	}
}

func TestPickerAndBusy(t *testing.T) {
	data := t.TempDir()
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	copyPath := filepath.Join(tmp, "song.wav")
	src := filepath.Join(data, "song.wav")
	for _, p := range []string{copyPath, src} {
		if err := os.WriteFile(p, nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var session Session
	err := session.Run(data, true, func() error {
		if session.Run(data, false, nil) != ErrBusy {
			t.Fatal("allowed switch")
		}
		return DiscardPickerCopies([]string{src, copyPath})
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(src); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(copyPath); !os.IsNotExist(err) {
		t.Fatal("copy remains")
	}
}
