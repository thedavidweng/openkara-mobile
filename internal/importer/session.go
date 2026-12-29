package importer

import (
	"errors"
	"os"
	"path/filepath"
	"sync"
)

var ErrBusy = errors.New("an import or library change is already running")

type Session struct{ mu sync.Mutex }

// Run serializes imports with switches and deletions. A killed import leaves a receipt for Prepare.
func (s *Session) Run(data string, importingSongs bool, work func() error) error {
	if !s.mu.TryLock() {
		return ErrBusy
	}
	defer s.mu.Unlock()
	if !importingSongs {
		return work()
	}
	path := filepath.Join(data, ".songs-pending")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		return err
	}
	defer os.Remove(path)
	return work()
}

func DiscardPickerCopies(paths []string) error {
	root, err := os.OpenRoot(os.TempDir())
	if err != nil {
		return err
	}
	defer root.Close()
	var result error
	for _, path := range paths {
		rel, e := filepath.Rel(os.TempDir(), path)
		if e != nil || !filepath.IsLocal(rel) {
			continue
		}
		info, e := root.Lstat(rel)
		if e != nil || !info.Mode().IsRegular() {
			continue
		}
		result = errors.Join(result, root.Remove(rel))
	}
	return result
}
