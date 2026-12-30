package driveauth

import (
	"context"
	"errors"
	"time"

	"github.com/egoist/mygo"
)

func native(ctx context.Context, method, value string) (string, error) {
	// Once a Keychain mutation starts, wait for its acknowledgement before
	// releasing the lock or changing the in-memory account.
	if method == "save" || method == "delete" {
		if ctx.Err() != nil {
			return "", ErrCanceled
		}
		ctx = context.WithoutCancel(ctx)
	}
	plugin := mygo.Native("driveauth")
	var result string
	err := plugin.Call(ctx, method, map[string]string{"value": value}, &result)
	if err == nil {
		return result, nil
	}
	if ctx.Err() != nil {
		if method == "open" {
			cleanup, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			_ = plugin.Call(cleanup, "cancel", map[string]string{"value": value}, nil)
		}
		return "", ErrCanceled
	}
	var failure *mygo.NativeError
	if errors.As(err, &failure) {
		switch failure.Code {
		case "cancel":
			return "", ErrCanceled
		case "offline":
			return "", ErrOffline
		case "config":
			return "", ErrConfig
		}
	}
	return "", ErrAuth
}
