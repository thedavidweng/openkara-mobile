// Command mobile is OpenKara for phones and tablets.
package main

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo"

	core "github.com/thedavidweng/openkara/internal/app"
	"github.com/thedavidweng/openkara/internal/config"
	"github.com/thedavidweng/openkara/internal/desktop"
	"github.com/thedavidweng/openkara/mobile/internal/importer"
	"github.com/thedavidweng/openkara/mobile/internal/mobile"
)

func start(ctx context.Context) (*desktop.App, bool, error) {
	data, err := config.AppDataDir()
	if err != nil {
		return nil, false, err
	}
	root := filepath.Join(data, "library")
	if err := installSample(root); err != nil {
		return nil, false, err
	}
	if err := mobile.ClearDriveCache(data); err != nil {
		return nil, false, err
	}
	interrupted, err := importer.Prepare(ctx, data)
	if err != nil {
		return nil, false, err
	}
	if interrupted {
		slog.Info("cleaned up interrupted library import")
	}
	runtime, err := core.NewRuntime(ctx, core.RuntimeOptions{AppDataDir: data})
	if err != nil {
		return nil, false, err
	}
	app := desktop.NewApp(runtime, mygo.RunOnMain)
	// Mobile has no microphone meter. Detach the desktop level callback so
	// even a silent mic doesn't post to the UI thread every 33 ms.
	if mic := runtime.Services.Microphone; mic != nil {
		mic.SetLevelHook(nil)
	}
	return app, interrupted, nil
}

func main() {
	started := time.Now()
	mygo.App.SetName("OpenKara")
	mygo.App.WhenReady(func() {
		app, interrupted, err := start(context.Background())
		if err != nil {
			slog.Error("start", "err", err)
			os.Exit(1)
		}
		app.Store.RefreshLibrary()
		library := mobile.Open(app.Store, interrupted)
		library.OnReadyToShow(func() { slog.Info("ready", "after", time.Since(started).Round(time.Millisecond)) })
	})
	if err := mygo.App.Run(); err != nil {
		slog.Error("run", "err", err)
		os.Exit(1)
	}
}
