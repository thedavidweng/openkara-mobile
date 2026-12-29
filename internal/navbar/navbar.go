// Package navbar takes the system's bar off a page that has one of its own.
package navbar

import (
	"context"

	"github.com/egoist/mygo"
)

// Hide hides the navigation bar for as long as the page in front shows. The page
// still goes back with a swipe from the left edge.
func Hide(ctx context.Context) error {
	return mygo.Native("navbar").Call(ctx, "hide", nil, nil)
}
