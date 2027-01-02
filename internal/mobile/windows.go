package mobile

import (
	"context"
	_ "embed"
	"fmt"
	"log/slog"
	"runtime"
	"runtime/debug"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/thedavidweng/openkara/internal/config"
	"github.com/thedavidweng/openkara/internal/model"
	"github.com/thedavidweng/openkara/internal/ui/state"
	"github.com/thedavidweng/openkara/mobile/internal/navbar"
	"github.com/thedavidweng/openkara/mobile/internal/tabbar"
)

//go:embed tabs/library.png
var libraryTab []byte

//go:embed tabs/online.png
var onlineTab []byte

//go:embed tabs/room.png
var roomTab []byte

// windows are the system's: a phone has one for each tab, a tablet one.
type windows struct {
	app  *App
	tabs []*mygo.Window
	// chosen is the tab in front, which other windows are pushed over.
	chosen  int
	lyrics  *mygo.Window
	opening bool
	// playlist is the one open over the library, which the lyrics go over.
	playlist                           *mygo.Window
	settingsPageWindow, sizePageWindow *mygo.Window
}

func Open(store *state.Store, interrupted bool) *mygo.Window {
	w := &windows{}
	followSystem(store)
	followTextSize()
	tablet := mygo.Screen.PrimaryDisplay().Label == "iPad"
	w.app = newApp(store, tablet, w)
	w.app.imp.attach()
	w.app.drive.restore()
	if interrupted {
		w.app.imp.showInterrupted()
	}
	store.CoverArtBackdrop.Set(false) // It would hide the color of the page and of the card.
	front := ui.NewSignal(true)
	mygo.Power.OnSuspend(func() { front.Set(false) })
	mygo.Power.OnResume(func() { front.Set(true) })
	stayAwake(store, front, func() func() { return mygo.Power.KeepAwake("Playing a song", true) })
	if tablet {
		w.tabs = []*mygo.Window{window(w.app.tabletView, &mygo.WindowOptions{Title: "OpenKara"})}
	} else {
		w.openTabs()
	}
	return w.tabs[0]
}

func window(view func(), options *mygo.WindowOptions) *mygo.Window {
	// Rebuild only the contents, keeping windows, navigation and app state.
	options.Content = ui.View(func() {
		ui.DynamicOn(currentType.Get, func(typography) { view() })
	})
	options.BackgroundColor = pageBackground
	return mygo.NewWindow(*options)
}

func (w *windows) openTabs() {
	a := w.app
	items := []mygo.TabItem{{Symbol: "music.note", Icon: libraryTab}, {Symbol: "globe", Icon: onlineTab}, {Symbol: "person.2", Icon: roomTab}}
	library := func() {
		if runtime.GOOS == "ios" {
			visible := make(chan bool, 8)
			go func() {
				for show := range visible {
					if err := tabbar.Sheet(context.Background(), show); err != nil {
						slog.Error("sheet tab bar", "err", err)
					}
				}
			}()
			ui.Effect(func() { visible <- a.imp.choice.Get() || a.imp.switcher.Get() || a.drive.panel.Get() })
			ui.OnCleanup(func() { visible <- false; close(visible) })
		}
		a.libraryPage()
	}
	views := []func(){library, a.comingPage(onlineSection), a.comingPage(roomSection)}
	titles := func() []string {
		names := make([]string, len(items))
		for i := range names {
			names[i] = a.text(sectionKey(section(i)))
		}
		return names
	}
	for i := range items {
		items[i].Window = window(views[i], &mygo.WindowOptions{Title: titles()[i], Hidden: true})
		if runtime.GOOS != "ios" {
			items[i].Title = titles()[i]
		}
		w.tabs = append(w.tabs, items[i].Window)
	}
	tabs, err := mygo.NewTabs(items...)
	if err != nil {
		slog.Error("tabs", "err", err)
		return
	}
	tabs.OnSelect(func(i int) { w.chosen = i })
	if runtime.GOOS != "ios" {
		mygo.App.OnLocaleChanged(func(string) {
			for i, title := range titles() {
				tabs.SetTitle(i, title)
			}
		})
		return
	}
	// One goroutine names them in order, or an older language could come last.
	names := make(chan []string, 8)
	go func() {
		for titles := range names {
			if err := tabbar.Finish(context.Background(), titles); err != nil {
				slog.Error("name the tabs", "err", err)
			}
		}
	}()
	names <- titles()
	mygo.App.OnLocaleChanged(func(string) { names <- titles() })
}

func (w *windows) push(title string, view func(), hideTabs bool) *mygo.Window {
	child := window(view, &mygo.WindowOptions{Title: title, Hidden: true, HideTabsWhenPushed: hideTabs})
	under := w.tabs[w.chosen]
	if w.playlist != nil && w.chosen == int(librarySection) {
		under = w.playlist // Going over the tab itself would close it.
	}
	under.Push(child)
	if hideTabs && runtime.GOOS == "ios" {
		child.OnClosed(func() {
			go func() {
				if err := navbar.Settle(context.Background()); err != nil {
					slog.Error("lay out the page", "err", err)
				}
			}()
		})
	}
	return child
}

func (w *windows) openLyrics() {
	if w.lyrics != nil || w.opening {
		return
	}
	open := func() {
		w.opening = false
		w.lyrics = w.push(w.app.store.T("phone.lyrics"), w.app.singPage, true)
		w.lyrics.OnClosed(func() { w.lyrics = nil })
	}
	if runtime.GOOS != "ios" {
		open()
		return
	}
	w.opening = true
	go func() {
		if err := navbar.HideNext(context.Background()); err != nil {
			slog.Error("hide the bar", "err", err)
		}
		mygo.RunOnMain(open)
	}()
}

func (w *windows) closeLyrics() {
	if w.lyrics != nil {
		w.lyrics.Pop()
	}
}

func (w *windows) openSettings() {
	w.app.textDetail.Set(false)
	title := func() string { return w.app.store.T("settings.title") }
	page := w.push(title(), w.app.settingsPage, true)
	w.settingsPageWindow = page
	page.OnClosed(func() { w.settingsPageWindow = nil })
	page.OnClosed(mygo.App.OnLocaleChanged(func(string) { page.SetTitle(title()) }))
}

func (w *windows) openPlaylist(playlist model.Playlist) {
	list := newSongList()
	list.showPlaylist(w.app.store, playlist.ID)
	page := w.push(playlist.Name, w.app.playlistPage(list), false)
	w.playlist = page
	page.OnClosed(func() {
		if w.playlist == page {
			w.playlist = nil
		}
		list.dismiss(w.app.store)
	})
}

func (w *windows) setAppearance(preference config.ThemePreference) { setAppearance(preference) }

func (w *windows) setLanguage(code string) { mygo.App.SetLocale(code) }

// version is what the Settings screen shows as the app's version.
//
// It carries the commit the build was made from, so someone testing a build
// can tell which one they are holding: two builds of the same version
// otherwise look the same on the device.
func (w *windows) version() string {
	version := mygo.App.Version()
	if version == "" {
		version = "dev"
	}
	commit := appCommit()
	if commit == "" {
		return version
	}
	return fmt.Sprintf("%s (%s %s)", version, w.app.store.T("settings.about.build"), commit)
}

// appCommit is the short commit the build was made from, when the build
// knows it.
func appCommit() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}
	for _, setting := range info.Settings {
		if setting.Key == "vcs.revision" && setting.Value != "" {
			if len(setting.Value) > 7 {
				return setting.Value[:7]
			}
			return setting.Value
		}
	}
	return ""
}

func (w *windows) screen() (width, height float32) {
	bounds := mygo.Screen.PrimaryDisplay().Bounds
	return float32(bounds.Width), float32(bounds.Height)
}

func setAppearance(preference config.ThemePreference) {
	source := mygo.ThemeSystem
	switch preference {
	case config.ThemeLight:
		source = mygo.ThemeLight
	case config.ThemeDark:
		source = mygo.ThemeDark
	}
	mygo.Theme.SetSource(source)
}

// followSystem takes the language and the appearance of the system until the
// user chooses others. Where nothing is chosen the desktop app is in English
// and dark.
func followSystem(store *state.Store) {
	codes := []string{"en"}
	for _, locale := range store.Services.I18n.SupportedLocales() {
		if locale.Code != "en" {
			codes = append(codes, locale.Code)
		}
	}
	mygo.App.SetLanguages(codes...)
	speak := func(code string) {
		if store.Services.I18n.SetLocale(code) {
			store.Locale.Set(code)
		}
	}
	speak(mygo.App.Locale())
	mygo.App.OnLocaleChanged(speak)
	cfg := store.Services.Config.Config()
	if cfg.ThemePreference == nil {
		store.ThemePreference.Set(config.ThemeSystem)
	}
	setAppearance(store.ThemePreference.Peek())
}

func (w *windows) openTypePage() {
	parent := w.settingsPageWindow
	if parent == nil || w.sizePageWindow != nil || w.opening {
		return
	}
	w.opening = true
	go func() {
		if runtime.GOOS == "ios" {
			_ = navbar.HideNext(context.Background())
		}
		mygo.RunOnMain(func() {
			w.opening = false
			if w.settingsPageWindow != parent {
				return
			}
			page := window(w.app.typeDetailWindow, &mygo.WindowOptions{Title: w.app.text("mobile.textSize.title"), Hidden: true, HideTabsWhenPushed: true})
			w.sizePageWindow = page
			page.OnClosed(func() { w.sizePageWindow = nil })
			parent.Push(page)
		})
	}()
}
