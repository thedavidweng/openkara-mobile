//go:build !ios

package driveauth

import "testing"

func TestUnsupported(t *testing.T) {
	ctx := t.Context()
	if Authorize(ctx) != ErrConfig || Disconnect(ctx) != ErrConfig {
		t.Fatal("expected configuration error")
	}
	if token, err := Token(ctx); token != "" || err != ErrConfig {
		t.Fatal("unexpected credentials")
	}
}
