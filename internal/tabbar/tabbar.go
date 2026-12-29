// Package tabbar finishes the iPhone's system tab bar, which mygo.NewTabs makes.
package tabbar

import (
	"context"

	"github.com/egoist/mygo"
)

// Finish names the tabs and gives the chosen one the color of the main text.
// MyGo shows a navigation bar above every tab it is given a title for, and the
// library draws its own title, so the titles come here instead.
func Finish(ctx context.Context, titles []string) error {
	return mygo.Native("tabbar").Call(ctx, "finish", map[string][]string{"titles": titles}, nil)
}

// Sheet keeps the native tabs out of the way of the library's modal panel.
func Sheet(ctx context.Context, visible bool) error {
	return mygo.Native("tabbar").Call(ctx, "sheet", map[string]bool{"visible": visible}, nil)
}
