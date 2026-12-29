package mobile

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/dustin/go-humanize"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/thedavidweng/openkara/internal/model"
	"github.com/thedavidweng/openkara/internal/ui/state"
	"github.com/thedavidweng/openkara/mobile/internal/importer"
)

var audioExts = []string{"mp3", "m4a", "aac", "flac", "wav", "ogg", "aiff", "aif"}

type cardKind int

const (
	cardNone cardKind = iota
	cardPreparing
	cardSongs
	cardFolder
	cardPartial
	cardDuplicates
	cardWaitSwitch
	cardFailed
	cardSpace
	cardInterrupted
)

type skipLine struct {
	name, reason string
}

type cardState struct {
	kind          cardKind
	title, second string
	done, total   int64
	percent       int
	skips         []skipLine
	switchID      string
	canRetry      bool
	canClose      bool
}

type imports struct {
	app       *App
	session   importer.Session
	card      *ui.Signal[cardState]
	choice    *ui.Signal[bool]
	switcher  *ui.Signal[bool]
	busy      *ui.Signal[bool]
	layout    *ui.Signal[Layout]
	anchor    ui.Element
	switchAt  ui.Element
	hasSwitch bool

	pickAudio  func() []string
	pickFolder func() string
	ask        func(title, body string, buttons []string, def, cancel int) int
	keep       func() func()
	post       func(func())

	cancel     context.CancelFunc
	preparing  bool
	askingStop bool
	songPaths  []string
	folderPath string
	retrySongs bool
	lastTick   time.Time
	lastPct    int
	announced  int
	release    func()
}

func newImports(a *App) *imports {
	return &imports{
		app: a, card: ui.NewSignalFunc(cardState{}, nil), choice: ui.NewSignal(false),
		switcher: ui.NewSignal(false), busy: ui.NewSignal(false), layout: ui.NewSignal(Phone),
		pickAudio: func() []string { return nil }, pickFolder: func() string { return "" },
		ask:  func(string, string, []string, int, int) int { return 0 },
		keep: func() func() { return func() {} },
		post: func(fn func()) { fn() },
	}
}

func (m *imports) attach() {
	m.post = mygo.RunOnMain
	m.keep = func() func() { return mygo.Power.KeepAwake("Importing", true) }
	m.pickAudio = func() []string {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title: m.app.text("mobile.import.songs"), Multiple: true,
			Filters: []mygo.FileFilter{{Name: m.app.text("mobile.import.songs"), Extensions: audioExts}},
		})
		if err != nil {
			return nil
		}
		return paths
	}
	m.pickFolder = func() string {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title: m.app.text("mobile.import.library"), Directory: true,
		})
		if err != nil || len(paths) == 0 {
			return ""
		}
		return paths[0]
	}
	m.ask = func(title, body string, buttons []string, def, cancel int) int {
		res, err := mygo.Dialog.Message(mygo.MessageOptions{
			Title: title, Message: body, Buttons: buttons, DefaultButton: def, CancelButton: cancel,
		})
		if err != nil {
			return cancel
		}
		return res.Button
	}
}

func (m *imports) showInterrupted() {
	m.card.Set(cardState{
		kind: cardInterrupted, title: m.app.text("mobile.import.failedTitle"),
		second: m.app.text("mobile.import.interruptedBody"), canClose: true,
	})
}

func (m *imports) importing() bool { return m.busy.Get() }

func (m *imports) openChoice() {
	if m.importing() {
		return
	}
	m.switcher.Set(false)
	m.choice.Set(true)
}

func (m *imports) closeChoice() { m.choice.Set(false) }

func (m *imports) chooseSongs() {
	m.closeChoice()
	go m.runPick(true)
}

func (m *imports) chooseFolder() {
	m.closeChoice()
	go m.runPick(false)
}

func (m *imports) runPick(songs bool) {
	if songs {
		paths := m.pickAudio()
		m.post(func() { m.startSongs(paths) })
		return
	}
	path := m.pickFolder()
	m.post(func() { m.startFolder(path) })
}

func (m *imports) startSongs(paths []string) {
	if len(paths) == 0 {
		return
	}
	m.songPaths, m.retrySongs = paths, true
	m.begin(true)
}

func (m *imports) startFolder(path string) {
	if path == "" {
		return
	}
	m.folderPath, m.retrySongs = path, false
	m.begin(false)
}

func (m *imports) begin(songs bool) {
	if m.importing() {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	m.cancel, m.preparing, m.askingStop = cancel, true, false
	m.lastTick, m.lastPct, m.announced = time.Time{}, -1, -1
	m.busy.Set(true)
	m.card.Set(cardState{kind: cardPreparing, title: m.app.text("mobile.import.preparing")})
	m.app.library.scroll.ScrollTo(0, 0)
	m.release = m.keep()
	data := m.dataDir()
	go func() {
		var finish func()
		err := m.session.Run(data, songs, func() error {
			if songs {
				finish = m.importSongs(ctx)
				return nil
			}
			finish = m.importFolder(ctx)
			return nil
		})
		m.post(func() {
			if finish != nil {
				finish()
			}
			if err == nil || !m.importing() {
				return
			}
			m.finishBusy()
			if errors.Is(err, importer.ErrBusy) {
				m.card.Set(cardState{})
				return
			}
			m.card.Set(cardState{
				kind: cardFailed, title: m.app.text("mobile.import.failedTitle"),
				second: m.app.text("mobile.import.failedBody"), canRetry: true, canClose: true,
			})
		})
	}()
}

func (m *imports) dataDir() string {
	if m.app.store.Services != nil && m.app.store.Services.Config != nil {
		return m.app.store.Services.Config.Dir()
	}
	return ""
}

func (m *imports) importSongs(ctx context.Context) func() {
	svc := m.app.store.Services.Library
	result := importer.ImportSongs(ctx, svc, m.songPaths, func(p importer.SongsProgress) {
		m.post(func() { m.progressSongs(p) })
	})
	_ = importer.DiscardPickerCopies(m.songPaths)
	return func() { m.songsDone(&result) }
}

func (m *imports) importFolder(ctx context.Context) func() {
	cfg := m.app.store.Services.Config
	started := false
	lib, n, err := importer.ImportFolder(ctx, cfg, m.folderPath, func(done, total int64) {
		started = true
		m.post(func() { m.progressFolder(done, total) })
	})
	canceled := ctx.Err() != nil
	return func() { m.folderDone(&lib, n, err, started, canceled) }
}

func (m *imports) progressSongs(p importer.SongsProgress) {
	if !m.importing() {
		return
	}
	m.preparing = false
	pct := 0
	if p.Total > 0 {
		pct = p.Done * 100 / p.Total
	}
	if !m.allowTick(pct, int64(p.Done)) {
		return
	}
	m.card.Set(cardState{
		kind: cardSongs, title: m.app.text("mobile.import.importing"),
		second: fill(m.app.text("mobile.import.progressSongs"), "{{done}}", strconv.Itoa(p.Done), "{{total}}", strconv.Itoa(p.Total)),
		done:   int64(p.Done), total: int64(p.Total), percent: pct,
	})
}

func (m *imports) progressFolder(done, total int64) {
	if !m.importing() {
		return
	}
	m.preparing = false
	pct := 0
	if total > 0 {
		pct = int(done * 100 / total)
	}
	if !m.allowTick(pct, done) {
		return
	}
	m.card.Set(cardState{
		kind: cardFolder, title: m.app.text("mobile.import.importing"),
		second: fill(m.app.text("mobile.import.progressSize"), "{{done}}", humanize.Bytes(uint64(max(done, 0))), "{{total}}", humanize.Bytes(uint64(max(total, 0)))),
		done:   done, total: total, percent: pct,
	})
}

func (m *imports) announceProgress(pct int) {
	step := pct / 25 * 25
	if step <= m.announced || step == 0 {
		return
	}
	m.announced = step
	ui.Current().Announce(fill(m.app.text("mobile.import.progressA11y"), "{{percent}}", strconv.Itoa(step)))
}

func (m *imports) allowTick(pct int, done int64) bool {
	now := time.Now()
	if !m.lastTick.IsZero() && now.Sub(m.lastTick) < 200*time.Millisecond && pct < 100 {
		return false
	}
	if pct < m.lastPct {
		return false
	}
	if prev := m.card.Peek(); prev.kind != cardPreparing && done < prev.done {
		return false
	}
	m.lastTick, m.lastPct = now, pct
	return true
}

func (m *imports) songsDone(result *importer.SongsResult) {
	m.finishBusy()
	m.askingStop = false
	if errors.Is(result.Err, syscall.ENOSPC) && len(result.Imported) == 0 && !result.Canceled {
		m.alertSpace(result.Needed, result.Available, true)
		return
	}
	imported, dups := len(result.Imported), 0
	var skips []skipLine
	for _, skip := range result.Skipped {
		if skip.Reason == importer.SongsDuplicate {
			dups++
			continue
		}
		skips = append(skips, skipLine{filepath.Base(skip.Path), m.reasonText(skip.Reason)})
	}
	if result.Canceled {
		if imported > 0 {
			m.toastDone(imported)
			m.app.store.RefreshLibrary()
		}
		m.card.Set(cardState{})
		return
	}
	if imported == 0 && dups == 0 {
		m.alertPick("mobile.import.noSongsTitle", "mobile.import.noSongsBody", true)
		return
	}
	m.app.store.RefreshLibrary()
	switch {
	case imported == 0 && dups > 0 && len(skips) == 0:
		m.card.Set(cardState{
			kind: cardDuplicates, title: m.app.text("mobile.import.allDuplicates"),
			second: m.app.plural("mobile.import.duplicates_", dups), canClose: true,
		})
	case dups > 0 || len(skips) > 0:
		second := ""
		if dups > 0 {
			second = m.app.plural("mobile.import.duplicates_", dups)
		}
		m.card.Set(cardState{
			kind: cardPartial, title: m.app.plural("mobile.import.done_", imported),
			second: second, skips: skips, canClose: true,
		})
	default:
		m.toastDone(imported)
		m.card.Set(cardState{})
	}
}

func (m *imports) folderDone(lib *model.RegisteredLibrary, n int, err error, started, canceled bool) {
	m.finishBusy()
	if canceled || errors.Is(err, context.Canceled) {
		m.card.Set(cardState{})
		return
	}
	if err != nil {
		if !started {
			m.folderAlert(err)
			return
		}
		var space *importer.SpaceError
		if errors.As(err, &space) {
			m.card.Set(cardState{
				kind: cardSpace, title: m.app.text("mobile.import.spaceTitle"),
				second:   fill(m.app.text("mobile.import.spaceBody"), "{{need}}", humanize.Bytes(uint64(max(space.Needed, 0))), "{{free}}", humanize.Bytes(uint64(max(space.Available, 0)))),
				canRetry: true, canClose: true,
			})
			return
		}
		m.card.Set(cardState{
			kind: cardFailed, title: m.app.text("mobile.import.failedTitle"),
			second: m.app.text("mobile.import.failedBody"), canRetry: true, canClose: true,
		})
		return
	}
	m.app.store.RefreshLibrary()
	title := fill(m.app.text("mobile.import.libraryDone"), "{{name}}", lib.DisplayName)
	second := m.app.plural("mobile.import.songCount_", n)
	if m.app.playing() != nil {
		m.card.Set(cardState{kind: cardWaitSwitch, title: title, second: second, switchID: lib.ID, canClose: true})
		return
	}
	m.switchTo(lib.ID, title, second)
}

func (m *imports) folderAlert(err error) {
	m.card.Set(cardState{})
	switch {
	case errors.Is(err, importer.ErrInvalid):
		m.alertPick("mobile.import.notLibraryTitle", "mobile.import.notLibraryBody", false)
	case errors.Is(err, importer.ErrNewer):
		go func() {
			m.ask(m.app.text("mobile.import.newerTitle"), m.app.text("mobile.import.newerBody"), []string{m.app.text("common.close")}, 0, 0)
		}()
	case errors.Is(err, importer.ErrDamaged):
		m.alertPick("mobile.import.damagedTitle", "mobile.import.damagedBody", false)
	default:
		var space *importer.SpaceError
		if errors.As(err, &space) {
			m.alertSpace(uint64(max(space.Needed, 0)), uint64(max(space.Available, 0)), false)
			return
		}
		m.card.Set(cardState{
			kind: cardFailed, title: m.app.text("mobile.import.failedTitle"),
			second: m.app.text("mobile.import.failedBody"), canRetry: true, canClose: true,
		})
	}
}

func (m *imports) alertPick(title, body string, songs bool) {
	go func() {
		btn := m.ask(m.app.text(title), m.app.text(body), []string{m.app.text("common.cancel"), m.app.text("mobile.import.chooseAgain")}, 1, 0)
		m.post(func() {
			if btn == 1 {
				if songs {
					m.chooseSongs()
				} else {
					m.chooseFolder()
				}
			}
		})
	}()
}

func (m *imports) alertSpace(need, free uint64, songs bool) {
	body := fill(m.app.text("mobile.import.spaceBody"), "{{need}}", humanize.Bytes(need), "{{free}}", humanize.Bytes(free))
	go func() {
		btn := m.ask(m.app.text("mobile.import.spaceTitle"), body, []string{m.app.text("common.cancel"), m.app.text("common.retry")}, 1, 0)
		m.post(func() {
			if btn != 1 {
				return
			}
			if songs {
				m.begin(true)
			} else {
				m.begin(false)
			}
		})
	}()
}

func (m *imports) reasonText(reason importer.SongsReason) string {
	switch reason {
	case importer.SongsUnsupported:
		return m.app.text("mobile.import.reasonFormat")
	case importer.SongsInvalid:
		return m.app.text("mobile.import.reasonDamaged")
	default:
		return m.app.text("mobile.import.reasonUnreadable")
	}
}

func (m *imports) toastDone(n int) {
	m.app.store.Notify(state.ToastSuccess, m.app.plural("mobile.import.done_", n), "")
}

func (m *imports) cancelImport() {
	if !m.importing() {
		return
	}
	if m.preparing {
		if m.cancel != nil {
			m.cancel()
		}
		return
	}
	if m.askingStop {
		return
	}
	m.askingStop = true
	body := m.app.text("mobile.import.stopSongs")
	if m.card.Peek().kind == cardFolder {
		body = m.app.text("mobile.import.stopLibrary")
	}
	go func() {
		btn := m.ask(m.app.text("mobile.import.stopTitle"), body, []string{m.app.text("mobile.import.stop"), m.app.text("mobile.import.continue")}, 1, 1)
		m.post(func() {
			m.askingStop = false
			if !m.importing() {
				return
			}
			if btn == 0 && m.cancel != nil {
				m.cancel()
			}
		})
	}()
}

func (m *imports) closeCard() {
	if m.importing() {
		return
	}
	m.card.Set(cardState{})
}

func (m *imports) retry() {
	m.card.Set(cardState{})
	if m.retrySongs {
		for _, path := range m.songPaths {
			if _, err := os.Stat(path); err != nil {
				m.chooseSongs()
				return
			}
		}
		m.begin(true)
		return
	}
	if m.folderPath == "" {
		m.chooseFolder()
		return
	}
	if _, err := os.Stat(m.folderPath); err != nil {
		m.chooseFolder()
		return
	}
	m.begin(false)
}

func (m *imports) finishBusy() {
	if m.cancel != nil {
		m.cancel()
		m.cancel = nil
	}
	if m.release != nil {
		m.release()
		m.release = nil
	}
	m.busy.Set(false)
	m.preparing = false
}

func playbackBlock(song *model.Song) string {
	ext := ""
	if song.OriginalExt != nil {
		ext = *song.OriginalExt
	} else if song.FilePath != nil {
		ext = strings.TrimPrefix(filepath.Ext(*song.FilePath), ".")
	}
	switch strings.ToLower(ext) {
	case "opus":
		return "Opus"
	case "wma":
		return "WMA"
	}
	return ""
}

func (a *App) plural(key string, count int) string {
	return plural(a.store.Locale.Get(), key, count)
}
