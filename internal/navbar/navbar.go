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

// Settle lays the page in front out again. After a page without tabs closes,
// UIKit leaves the one under it with room for no tabs.
func Settle(ctx context.Context) error {
	return mygo.Native("navbar").Call(ctx, "settle", nil, nil)
}
