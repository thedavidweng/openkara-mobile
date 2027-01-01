//go:build sample && drivesample

package main

import (
	"github.com/thedavidweng/openkara/mobile/internal/mobile"
	"io/fs"
)

func init() { library, _ := fs.Sub(sample, "sample/library"); mobile.UseDriveFixture(library) }
