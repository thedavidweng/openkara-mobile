// Command mobile is OpenKara for phones and tablets.
package main

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	core "github.com/thedavidweng/openkara/internal/app"
	"github.com/thedavidweng/openkara/internal/config"
	"github.com/thedavidweng/openkara/internal/desktop"
	"github.com/thedavidweng/openkara/mobile/internal/mobile"
)

func start(ctx context.Context) (*desktop.App, error) {
	data, err := config.AppDataDir()
	if err != nil {
		return nil, err
	}
	root := filepath.Join(data, "library")
	if err := installSample(root); err != nil {
		return nil, err
	}
	runtime, err := core.NewRuntime(ctx, core.RuntimeOptions{AppDataDir: data, LibraryRoot: root})
	if err != nil {
		return nil, err
	}
	return desktop.NewApp(runtime, mygo.RunOnMain), nil
}

func main() {
	started := time.Now()
	mygo.App.SetName("OpenKara")
	mygo.App.WhenReady(func() {
		app, err := start(context.Background())
		if err != nil {
			slog.Error("start", "err", err)
			os.Exit(1)
		}
		app.Store.RefreshLibrary()
		var library *mygo.Window
		view := mobile.LibraryView(app.Store, func(title string) {
			library.Push(mygo.NewWindow(mygo.WindowOptions{Title: title, Hidden: true, Content: ui.View(mobile.SingView(app.Store))}))
		})
		library = mygo.NewWindow(mygo.WindowOptions{Title: "Library", Content: ui.View(view)})
		library.OnReadyToShow(func() { slog.Info("ready", "after", time.Since(started).Round(time.Millisecond)) })
	})
	if err := mygo.App.Run(); err != nil {
		slog.Error("run", "err", err)
		os.Exit(1)
	}
}
