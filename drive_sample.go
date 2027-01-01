//go:build sample && drivesample

package main

import (
	"io/fs"

	"github.com/thedavidweng/openkara/mobile/internal/mobile"
)

func init() { library, _ := fs.Sub(sample, "sample/library"); mobile.UseDriveFixture(library) }
