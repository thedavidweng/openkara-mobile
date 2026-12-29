// Package navbar takes the system's bar off a page that has one of its own.
package navbar

import (
	"context"

	"github.com/egoist/mygo"
)

// HideNext hides the navigation bar for as long as the page pushed next shows.
// The page still goes back with a swipe from the left edge.
func HideNext(ctx context.Context) error {
	return mygo.Native("navbar").Call(ctx, "hideNext", nil, nil)
}
