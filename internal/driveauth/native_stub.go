//go:build !ios

package driveauth

import "context"

func native(context.Context, string, string) (string, error) { return "", ErrConfig }
