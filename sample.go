//go:build sample

package main

import (
	"embed"
	"io/fs"
	"os"
	"path/filepath"
)

//go:embed all:sample/library
var sample embed.FS

// installSample copies the sample library in on the first start.
func installSample(root string) error {
	if _, err := os.Stat(filepath.Join(root, "openkara.db")); err == nil {
		return nil
	}
	library, err := fs.Sub(sample, "sample/library")
	if err != nil {
		return err
	}
	return os.CopyFS(root, library)
}
