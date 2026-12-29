package mobile

import (
	"context"
	_ "embed"
	"log/slog"
	"runtime"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/thedavidweng/openkara/internal/config"
	"github.com/thedavidweng/openkara/internal/model"
	"github.com/thedavidweng/openkara/internal/ui/state"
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
	chosen int
	lyrics *mygo.Window
}

func Open(store *state.Store, interrupted bool) *mygo.Window {
	w := &windows{}
	followSystem(store)
	tablet := mygo.Screen.PrimaryDisplay().Label == "iPad"
	w.app = newApp(store, tablet, w)
	w.app.imp.attach()
	if interrupted {
		w.app.imp.showInterrupted()
	}
	store.CoverArtBackdrop.Set(!tablet) // It would hide the card's color.
	if tablet {
		w.tabs = []*mygo.Window{window(w.app.tabletView, &mygo.WindowOptions{Title: "OpenKara"})}
	} else {
		w.openTabs()
	}
	return w.tabs[0]
}

func window(view func(), options *mygo.WindowOptions) *mygo.Window {
	options.Content, options.BackgroundColor = ui.View(view), pageBackground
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
			ui.Effect(func() { visible <- a.imp.choice.Get() || a.imp.switcher.Get() })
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
	w.tabs[w.chosen].Push(child)
	return child
}

func (w *windows) openLyrics() {
	if w.lyrics != nil {
		return
	}
	store := w.app.store
	w.lyrics = w.push(store.T("phone.lyrics"), singView(store), true)
	w.lyrics.OnClosed(func() { w.lyrics = nil })
}

func (w *windows) closeLyrics() {
	if w.lyrics != nil {
		w.lyrics.Pop()
	}
}

func (w *windows) openSettings() {
	title := func() string { return w.app.store.T("settings.title") }
	page := w.push(title(), w.app.settingsPage, true)
	page.OnClosed(mygo.App.OnLocaleChanged(func(string) { page.SetTitle(title()) }))
}

func (w *windows) openPlaylist(playlist model.Playlist) {
	list := newSongList()
	list.showPlaylist(w.app.store, playlist.ID)
	w.push(playlist.Name, w.app.playlistPage(list), false)
}

func (w *windows) setAppearance(preference config.ThemePreference) { setAppearance(preference) }

func (w *windows) setLanguage(code string) { mygo.App.SetLocale(code) }

func (w *windows) version() string { return mygo.App.Version() }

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
