//go:build comparefixture

package mobile

import (
	"context"

	"github.com/thedavidweng/openkara/mobile/internal/drive"
)

func init() {
	sampleSource = func() driveSource {
		ok := func(context.Context) error { return nil }
		return driveSource{drive.DemoReader(), ok, ok}
	}
}
