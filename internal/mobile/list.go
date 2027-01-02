package mobile

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/thedavidweng/openkara/internal/model"
	"github.com/thedavidweng/openkara/internal/ui/state"
	"github.com/thedavidweng/openkara/internal/ui/uikit"
)

const (
	touch  = 44 // the least a finger can hit
	rowGap = 4
)

// Reflow labels once text grows beyond the default layout's budget.
func enlargedText() bool { return effectiveTextSize() >= 8 }

func listLabel() style.Attr {
	if enlargedText() {
		return style.Wrap(true)
	}
	return style.SingleLine(true)
}

// Keep actions out of the text column at larger sizes.
func adaptiveRow() style.Attr {
	if enlargedText() {
		return style.Of(style.Direction(style.Vertical), style.Align(style.Stretch))
	}
	return style.Of()
}

type listLook struct {
	layout Layout
	// bare leaves out the title, the search and the filters, which a playlist
	// pushed over the library on a phone has no use for.
	bare        bool
	left, right float32
	// row is the height of a song, whose cover is cover wide and which starts
	// and ends start and end away from the edges of its background.
	row, cover, start, end float32
	gap                    float32
	stems                  bool
}

func lookOf(layout Layout) listLook {
	look := listLook{layout: layout, left: 20, right: 16, row: 62, cover: 46, start: 10, end: 4, gap: 14, stems: true}
	switch layout {
	case Phone:
		look.right, look.row, look.cover, look.start, look.end, look.gap = 20, 60, 48, 0, 0, 16
	case Compact:
		look.left, look.right, look.stems = 10, 10, false
	}
	look.row = max(look.row, 12+(font(17)+font(15))*1.35)
	return look
}

func (a *App) list(l *songList, look *listLook) {
	safe := ui.Current().SafeArea()
	rows := ui.NewMemoFunc(func() []row { return l.rows(a.store) }, nil)
	ui.List(rows, func(r row) string { return r.key }, func(r row, _ ui.ListRow) {
		switch r.kind {
		case headerRow:
			a.header(l, look)
		case songRow:
			a.songRow(r.song, look)
		case playlistRow:
			a.playlistRow(l, r.playlist, look)
		case stateRow:
			a.listState(l)
		case footerRow:
			ui.Box().Style(style.Height(func() float32 {
				room := safe.Get().Bottom + 16
				if look.layout == Phone && a.tablet {
					room += tabsHeight + tabsMargin
				}
				if look.layout == Phone && a.playing() != nil {
					room += playbackBarHeight() + 8
				}
				return room
			}))
		}
	}).EstimatedRowHeight(look.row+rowGap).Style(
		// The songs go on under the system's bars, which the footer clears: the
		// room MyGo leaves for them by itself is lost as the list changes.
		style.Position(style.Absolute), style.Left(0), style.Right(0), style.Top(0), style.Bottom(func() style.Length { return style.Offset(-safe.Get().Bottom) }),
	).TrackScroll(l.scroll).KeyboardDismiss()
}

func (a *App) header(l *songList, look *listLook) {
	if look.bare {
		ui.Box().Style(style.Height(8))
		return
	}
	a.imp.layout.Set(look.layout)
	ui.Column().Style(style.Width(style.Fill), style.Gap(look.gap), style.PaddingTop(a.belowBar(look.layout)), style.PaddingBottom(look.gap)).Children(func() {
		a.titleRow(l, look, func() string {
			if id := l.playlist.Get(); id != "" {
				for _, p := range a.store.Playlists.Get() {
					if p.ID == id {
						return p.Name
					}
				}
			}
			return a.imp.titleText("")
		})
		ui.Show(a.drive.active, func() {
			ui.Text(a.label("mobile.drive.readonly")).Style(style.PaddingLeft(look.left+look.start), style.Wrap(true), style.FontSize(font(14)), style.TextColor(dimColor))
		})
		ui.Show(func() bool { return a.imp.card.Get().kind != cardNone && l.playlist.Get() == "" }, func() {
			ui.Dynamic(func() { a.importCard(look) })
		})
		ui.Show(func() bool { return !a.emptyLibrary() }, func() { a.searchField(l, look) })
		ui.Show(func() bool {
			if a.emptyLibrary() {
				return false
			}
			// The sidebar has the filters, but for what was chosen before the
			// window grew.
			chosen := l.filter.Get()
			return look.layout != Wide || chosen == vocalSongs || chosen == playlists && l.playlist.Get() == ""
		}, func() { a.filters(l, look) })
	})
}

func (a *App) titleRow(l *songList, look *listLook, title func() string) {
	size := font(28)
	// Keep the two actions together when the title needs a separate line.
	flow := style.Of(style.Wrap(true), style.Align(style.Center), style.Justify(style.End))
	if enlargedText() {
		flow = style.Of(style.Direction(style.Vertical), style.Align(style.End))
	}
	ui.Row().Style(flow, style.Gap(8), style.PaddingLeft(look.left), style.PaddingRight(look.right)).Children(func() {
		ui.Row().Style(style.Width(pick(enlargedText(), style.Fill, style.Px(136))), style.Grow(pick(enlargedText(), float32(0), 1)), style.MinHeight(touch), style.Align(style.Center)).Children(func() {
			ui.Dynamic(func() {
				_ = a.store.LibraryStatus.Get()
				_ = a.imp.busy.Get()
				clickable := l.playlist.Get() == "" && a.imp.manyLibraries() && !a.imp.importing() && !a.store.LibraryStatus.Get().Loading
				name := title()
				if clickable {
					btn := ui.ButtonBase().Label(a.sentence(a.text("libraryRecovery.switchLibrary"), name)).Style(style.Grow(1), style.MinWidth(0), style.MinHeight(touch), style.Align(style.Center), style.Justify(style.Start), style.Gap(6), style.Pressed(style.Opacity(0.7))).OnClick(a.imp.openSwitch)
					btn.Children(func() {
						ui.Text(name).Role(ui.RoleHeading).Style(style.FontSize(size), style.FontWeight(style.Bold), style.TextColor(inkColor), style.MinWidth(0), listLabel())
						icon(uikit.IconChevronDown, 22, inkColor).Style(style.NoShrink(true))
					})
					a.imp.switchAt, a.imp.hasSwitch = btn, true
					return
				}
				ui.Text(name).Role(ui.RoleHeading).Style(style.FontSize(size), style.FontWeight(style.Bold), style.TextColor(inkColor), style.Grow(1), style.MinWidth(0), listLabel())
			})
		})
		ui.Show(func() bool { return look.layout == Phone || l == a.library && a.showImport() }, func() {
			ui.Row().Style(style.MaxWidth(style.Fill), style.Align(style.Center), style.Gap(8)).Children(func() {
				ui.Show(func() bool { return a.showImport() && l == a.library }, func() { a.importButton() })
				if look.layout != Phone {
					return
				}
				label := a.label("settings.title")
				button := ui.ButtonBase().Label(label).Style(style.MinHeight(touch), style.PaddingX(16), style.PaddingY(6), style.Radius(22), style.Background(fieldColor), style.Align(style.Center), style.Justify(style.Center), style.Pressed(style.Opacity(.6))).Children(func() {
					ui.Text(label).Style(style.FontSize(font(17)), style.FontWeight(style.Semibold), style.TextColor(inkColor), style.MinWidth(0), style.Wrap(true))
				})
				a.settingsButton(button)
			})
		})
	})
}

func (a *App) searchField(l *songList, look *listLook) {
	c := ui.Current()
	height := max(touch, font(16)*1.5+10)
	field := ui.Row().Role(ui.RoleSearch).Style(
		style.Height(height), style.Radius(14), style.Background(fieldColor), style.Align(style.Center), style.Gap(10),
		style.PaddingLeft(14), style.MarginLeft(look.left), style.MarginRight(look.right),
	)
	field.Children(func() {
		icon(uikit.IconSearch, 19, dimColor)
		ui.TextInputBase(l.query).Search().Autocorrect(false).ReturnKey(ui.ReturnSearch).Placeholder(a.label("mobile.search")).
			OnSubmit(c.Blur).OnChange(func() {
			// At accessibility sizes the top of the header can be a screen away from the field.
			if !enlargedText() {
				l.scroll.ScrollTo(0, 0)
			}
		}).Label(a.label("a11y.searchLibrary")).
			Style(style.Grow(1), style.MinWidth(0), style.Height(height), style.FontSize(font(17)), style.TextColor(inkColor), style.PlaceholderColor(dimColor), style.Align(style.Center)).FocusRing(false)
		ui.Show(func() bool { return l.query.Get() != "" }, func() {
			iconButton(a.label("catalog.streaming.clearSearch"), touch, func() { icon(uikit.IconClose, 18, dimColor) }).OnClick(func() { l.query.Set("") })
		}, func() { ui.Box().Style(style.Width(4)) })
	})
}

func (a *App) filters(l *songList, look *listLook) {
	pad := float32(16)
	if look.layout == Compact {
		pad = 14
	}
	layout := style.Overflow(style.ScrollX)
	pill := style.NoShrink(true)
	label := style.Of(style.SingleLine(true), style.NoShrink(true))
	if enlargedText() {
		layout = style.Wrap(true)
		pill = style.MaxWidth(style.Fill)
		label = style.Of(style.Wrap(true), style.MinWidth(0), style.TextAlign(style.Center))
	}
	group := ui.Row().Role(ui.RoleRadioGroup).FocusGroup(ui.Horizontal).Scrollbars(false).Style(
		style.Width(style.Fill), layout, style.Gap(8), style.PaddingLeft(look.left), style.PaddingRight(look.right),
	)
	group.Children(func() {
		for f, key := range []string{"mobile.filter.all", "mobile.filter.vocals", "playlist.section"} {
			chosen := func() bool { return l.filter.Get() == filter(f) }
			ui.ButtonBase().Role(ui.RoleRadio).Label(a.label(key)).Checked(chosen).Style(
				style.MinHeight(touch), style.PaddingY(7), style.PaddingX(pad), style.Radius(999), pill, style.Align(style.Center), style.Justify(style.Center),
				style.Background(func() style.Color { return pick(chosen(), inkColor, fieldColor) }),
				style.TextColor(func() style.Color { return pick(chosen(), onInkColor, inkColor) }),
				style.Pressed(style.Opacity(0.7)),
			).OnClick(func() { l.show(filter(f)) }).Children(func() {
				ui.Text(a.label(key)).Style(style.FontSize(font(15)), style.FontWeight(style.Semibold), label)
			})
		}
	})
}

func pick[T any](yes bool, a, b T) T {
	if yes {
		return a
	}
	return b
}

func (a *App) songRow(song *model.Song, look *listLook) {
	playing := func() bool {
		id := a.store.Playback.Get().SongID
		return id != nil && *id == song.Hash
	}
	// The stems of a song are found out after the song.
	stems := ui.NewMemoFunc(func() []style.Color { return stemsOf(a.store.SeparationProgress.Get()[song.Hash]) }, func(x, y []style.Color) bool { return len(x) == len(y) })
	ui.Box().Style(style.MinHeight(look.row+rowGap), style.PaddingBottom(rowGap), style.PaddingLeft(look.left), style.PaddingRight(look.right)).Children(func() {
		ui.Row().Style(
			style.MinHeight(look.row), style.Radius(16), style.Align(style.Center), adaptiveRow(), style.PaddingRight(look.end),
			style.Background(func() style.Color { return pick(look.layout != Phone && playing(), playingColor, style.Transparent) }),
		).Children(func() {
			ui.ButtonBase().Label(func() string {
				parts := []string{a.title(song), a.artist(song), a.text("mobile.original")}
				if count := len(stems.Get()); count > 0 {
					parts[2] = stemCount(a.store.Locale.Get(), count)
				}
				if playing() {
					parts = append(parts, a.text("a11y.nowPlaying"))
				}
				return a.sentence(parts...)
			}).Style(
				style.Grow(1), style.MinWidth(0), style.MinHeight(look.row), style.PaddingY(6), style.Align(style.Center), style.Justify(style.Start), style.Gap(12),
				style.PaddingLeft(look.start), style.Pressed(style.Opacity(0.6)),
			).OnClick(func() {
				if a.play(song, look.layout == Phone) && look.layout == Phone {
					a.host.openLyrics()
				}
			}).Children(func() {
				if !enlargedText() {
					a.cover(func() *model.Song { return song }, look.cover, 8)
				}
				ui.Column().Style(style.Grow(1), style.Basis(style.Px(0)), style.MinWidth(0), style.Gap(2)).Children(func() {
					ui.Text(func() string { return a.title(song) }).Style(listLabel(), style.FontSize(font(17)), style.FontWeight(style.Semibold), style.TextColor(inkColor))
					ui.Text(func() string { return a.artist(song) }).Style(listLabel(), style.FontSize(font(15)), style.TextColor(dimColor))
					if look.stems && enlargedText() {
						a.stemBars(stems.Get)
					}
				})
				if look.stems && !enlargedText() {
					a.stemBars(stems.Get)
				}
			})
			iconButton(func() string {
				return replaceTitle(a.text("mobile.addToQueue"), a.title(song))
			}, touch, func() { icon(uikit.IconPlus, 20, iconColor) }).OnClick(func() { a.enqueue(song) })
		})
	})
}

func names(title, second func() string) {
	line := func(text func() string, attrs ...style.Attr) {
		ui.Text(text).Style(style.SingleLine(true), style.MinWidth(0), style.MaxWidth(style.Fill)).Style(attrs...)
	}
	ui.Column().Style(style.Grow(1), style.Basis(style.Px(0)), style.MinWidth(0), style.Gap(2), style.Align(style.Start)).Children(func() {
		line(title, style.FontSize(font(16)), style.FontWeight(style.Semibold), style.TextColor(inkColor))
		line(second, style.FontSize(font(13)), style.TextColor(dimColor))
	})
}

func (a *App) stemBars(stems func() []style.Color) {
	ui.DynamicOn(func() int { return len(stems()) }, func(count int) {
		if count == 0 {
			ui.Text(a.label("mobile.original")).Style(style.FontSize(font(13)), style.TextColor(dimColor), listLabel(), style.NoShrink(true))
			return
		}
		ui.Row().Style(style.Gap(3), style.NoShrink(true)).Children(func() {
			for _, color := range stems() {
				ui.Box().Style(style.Width(4), style.Height(14), style.Radius(2), style.Background(color))
			}
		})
	})
}

func (a *App) cover(song func() *model.Song, size, radius float32) {
	ui.Box().Style(
		style.Size(style.Px(size), style.Px(size)), style.NoShrink(true), style.Radius(radius), style.Overflow(style.Clip),
		style.Background(fieldColor), style.Align(style.Center), style.Justify(style.Center),
	).Children(func() {
		ui.DynamicOn(func() *ui.Bitmap {
			return a.store.CoverBitmap(song(), model.CoverArtCard)
		}, func(picture *ui.Bitmap) {
			if picture == nil {
				icon(uikit.IconMusic, 20, dimColor)
				return
			}
			ui.Image(picture).Fit(ui.Cover).Style(style.Width(style.Fill), style.Height(style.Fill))
		})
	})
}

func (a *App) playlistRow(l *songList, playlist *model.Playlist, look *listLook) {
	ui.Box().Style(style.MinHeight(look.row+rowGap), style.PaddingBottom(rowGap), style.PaddingLeft(look.left), style.PaddingRight(look.right)).Children(func() {
		ui.ButtonBase().Label(playlist.Name).Style(
			style.Width(style.Fill), style.MinHeight(look.row), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(12),
			style.PaddingLeft(look.start), style.PaddingRight(12), style.Pressed(style.Opacity(0.6)),
		).OnClick(func() {
			if a.tablet {
				l.showPlaylist(a.store, playlist.ID)
				return
			}
			a.host.openPlaylist(*playlist)
		}).Children(func() {
			ui.Text(playlist.Name).Style(style.FontSize(font(16)), style.FontWeight(style.Semibold), style.TextColor(inkColor), listLabel(), style.MinWidth(0))
			icon(uikit.IconChevronRight, 18, dimColor)
		})
	})
}

type listStatus int

const (
	listLoading listStatus = iota
	listFailed
	playlistFailed
	listEmpty
	listNoPlaylists
	listNoResults
)

func (l *songList) status(store *state.Store) listStatus {
	library := store.LibraryStatus.Get()
	switch {
	case l.filter.Get() == playlists && l.playlist.Get() == "" && l.query.Get() == "" && library.Ready:
		return listNoPlaylists
	case l.playlist.Get() != "" && l.tracks.Get() == nil:
		return pick(l.failed.Get(), playlistFailed, listLoading)
	case len(store.Songs.Get()) > 0:
		return listNoResults
	case library.Error != nil:
		return listFailed
	case !library.Ready:
		return listLoading
	}
	return listEmpty
}

// listState stands in for the songs when there are none to show.
func (a *App) listState(l *songList) {
	ui.Column().Style(style.Width(style.Fill), style.Align(style.Center), style.Padding(170, 32, 32, 32), style.Gap(20)).Children(func() {
		ui.DynamicOn(func() listStatus { return l.status(a.store) }, func(status listStatus) {
			switch status {
			case listLoading:
				a.lateSpinner()
			case listFailed:
				a.failure("libraryRecovery.title", a.store.RefreshLibrary)
			case playlistFailed:
				a.failure("catalog.streaming.loadFailed", func() { l.readTracks(a.store) })
			case listEmpty:
				if a.drive.active() {
					notice(a.label("mobile.drive.emptyLibrary"))
					return
				}
				if a.imp.card.Get().kind != cardNone {
					return
				}
				icon(uikit.IconMusic, 44, dimColor)
				notice(a.label("phone.libraryEmpty"))
				ui.Text(a.label("mobile.import.empty")).Style(style.FontSize(font(15)), style.TextColor(dimColor), style.TextAlign(style.Center), style.Wrap(true), style.Width(style.Fill), style.MaxWidth(300), style.FixedLineHeight(font(15)*21/15), style.MarginTop(-12))
				ui.ButtonBase().Label(a.label("catalog.streaming.importTrack")).Style(
					style.MinHeight(50), style.MaxWidth(style.Fill), style.PaddingY(8), style.PaddingX(28), style.Radius(25), style.Align(style.Center), style.Justify(style.Center),
					style.Background(inkColor), style.Pressed(style.Opacity(0.7)), style.MarginTop(4),
				).Disabled(a.imp.importing).OnClick(a.imp.openChoice).Children(func() {
					ui.Text(a.label("catalog.streaming.importTrack")).Style(style.FontSize(font(16)), style.FontWeight(style.Semibold), style.TextColor(onInkColor), style.Wrap(true), style.TextAlign(style.Center))
				})
			case listNoPlaylists:
				notice(a.label("catalog.streaming.playlistsEmpty"))
			case listNoResults:
				notice(a.label("mobile.noResults"))
			}
		})
	})
}

func (a *App) failure(key string, retry func()) {
	notice(a.label(key))
	ui.ButtonBase().Label(a.label("common.retry")).Style(
		style.MinHeight(50), style.MaxWidth(style.Fill), style.PaddingY(8), style.PaddingX(28), style.Radius(25), style.Align(style.Center), style.Justify(style.Center),
		style.Background(inkColor), style.Pressed(style.Opacity(0.7)),
	).OnClick(retry).Children(func() {
		ui.Text(a.label("common.retry")).Style(style.FontSize(font(16)), style.FontWeight(style.Semibold), style.TextColor(onInkColor), style.Wrap(true), style.TextAlign(style.Center))
	})
}

func notice(text func() string) {
	ui.Text(text).Role(ui.RoleStatus).Style(style.FontSize(font(20)), style.FontWeight(style.Semibold), style.TextColor(inkColor), style.TextAlign(style.Center), style.Wrap(true))
}

// lateSpinner turns only once loading takes long enough to notice.
func (a *App) lateSpinner() {
	late := ui.NewSignal(false)
	ui.OnCleanup(ui.Current().After(300*time.Millisecond, func() { late.Set(true) }))
	ui.Show(late, func() { ui.Spinner().Label(a.label("common.loading")).Style(style.TextColor(dimColor)) })
}
