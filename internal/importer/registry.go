package importer

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/thedavidweng/openkara/internal/config"
	"github.com/thedavidweng/openkara/internal/library"
	"github.com/thedavidweng/openkara/internal/model"
)

const copies = "mobile-libraries"

// Prepare runs before the shared runtime opens any databases. Keep IDs stable across container moves.
func Prepare(ctx context.Context, data string) (bool, error) {
	cfg, err := config.Open(data)
	if err != nil {
		return false, err
	}
	c := cfg.Config()
	root := filepath.Join(data, "library")
	if len(c.Libraries) == 0 {
		svc, e := library.NewService(cfg)
		if e != nil {
			return false, e
		}
		defer svc.Close()
		if _, err = svc.AddLocalLibrary(ctx, root); err != nil {
			return false, err
		}
		c = cfg.Config()
	}
	dirty := false
	known := map[string]bool{}
	for i := range c.Libraries {
		l := &c.Libraries[i]
		if l.Kind != model.LibraryKindLocal {
			continue
		}
		name := filepath.Base(l.RootPath)
		var path string
		switch {
		case name == "library":
			path = root
		case name == "contents" && filepath.Base(filepath.Dir(filepath.Dir(l.RootPath))) == copies && strings.HasPrefix(filepath.Base(filepath.Dir(l.RootPath)), "copy-"):
			key := filepath.Base(filepath.Dir(l.RootPath))
			path = filepath.Join(data, copies, key, name)
			known[key] = true
		default:
			continue
		}
		if l.RootPath != path {
			l.RootPath = path
			dirty = true
		}
	}
	if dirty {
		if err := cfg.Update(func(next *config.AppConfig) { next.Libraries = c.Libraries }); err != nil {
			return false, err
		}
	}
	err = os.Remove(filepath.Join(data, ".songs-pending"))
	interrupted := err == nil
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return false, err
	}
	dir := filepath.Join(data, copies)
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return interrupted, nil
	}
	if err != nil {
		return false, err
	}

	for _, entry := range entries {
		name := entry.Name()
		if !entry.IsDir() || !strings.HasPrefix(name, "copy-") {
			continue
		}
		base := filepath.Join(dir, name)
		marker := filepath.Join(base, ".pending")
		if _, err = os.Stat(marker); errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return false, err
		}
		if known[name] {
			err = os.Remove(marker)
		} else {
			interrupted = true
			err = os.RemoveAll(base)
		}
		if err != nil {
			return false, err
		}
	}
	return interrupted, nil
}

func ImportFolder(ctx context.Context, cfg *config.Manager, source string, progress func(int64, int64)) (model.RegisteredLibrary, int, error) {
	var zero model.RegisteredLibrary
	dir := filepath.Join(cfg.Dir(), copies)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return zero, 0, err
	}
	base, err := os.MkdirTemp(dir, "copy-")
	if err != nil {
		return zero, 0, err
	}
	registered := false
	defer func() {
		if !registered {
			_ = os.RemoveAll(base)
		}
	}()
	marker := filepath.Join(base, ".pending")
	if err := os.WriteFile(marker, nil, 0o600); err != nil {
		return zero, 0, err
	}
	stage := filepath.Join(base, ".stage")
	count, err := CopyFolder(ctx, source, stage, progress)
	if err != nil {
		return zero, 0, err
	}
	if err := ctx.Err(); err != nil {
		return zero, 0, err
	}
	final := filepath.Join(base, "contents")
	if err := os.Rename(stage, final); err != nil {
		return zero, 0, err
	}
	name := filepath.Base(filepath.Clean(source))
	l := model.RegisteredLibrary{ID: config.LibraryIDForPath(final), Kind: model.LibraryKindLocal, RootPath: final, DisplayName: name}
	err = cfg.Update(func(c *config.AppConfig) {
		for n := 2; slices.ContainsFunc(c.Libraries, func(other model.RegisteredLibrary) bool { return strings.EqualFold(other.DisplayName, l.DisplayName) }); n++ {
			l.DisplayName = fmt.Sprintf("%s %d", name, n)
		}
		c.Libraries = append(c.Libraries, l)
	})
	if err != nil {
		return zero, 0, err
	}
	registered = true
	_ = os.Remove(marker)
	return l, count, nil
}
