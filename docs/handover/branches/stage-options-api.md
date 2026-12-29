# openkara stage options (package internal/ui/stage)

Branch feat/lyric-line-sizes. Never compiled, never tested.

```go
func PlaybackStageWith(store *appstate.Store, youtubeSlot func() ui.Element, options StageOptions) ui.Element

type StageOptions struct {
	Lyrics      LyricsSizes
	Transparent bool          // no background, no cover backdrop
	SideInset   float32       // room at each side of the lyrics; 0 = 40
	NoToolbar   bool          // no floating lyrics controls
	ReturnAfter time.Duration // back to the current line this long after a manual scroll, or on tapping a line; 0 = off
	MobileText  bool          // untimed lyrics 22/1.35, messages 17, no Add Lyrics button
}

type LyricsSizes struct {
	Line                 float32     // every other line; 0 = today's 32
	Current, CurrentLong float32     // line being sung; CurrentLong when it would take more than 2 rows; 0 = off
	Bold                 bool        // every line weight 700
	RomanCurrentOnly     bool        // romanization only under the line being sung
	NarrowBelow          float32     // on a stage narrower than this, Current is at most lyrics width / 8
	RomanSize, RomanGap  float32     // 0 = today's 19 and 4 (0 above word-by-word romanization)
	RomanColor           style.Color // unset = the line's color; set = one color, no word sweep on romanization
}
```

- `PlaybackStage` is unchanged; the zero `StageOptions` is the same as `PlaybackStage`.
- Options are read once, when the stage is made. To change them (iPad layout), make the stage anew, e.g. in `ui.DynamicOn`.
- `NarrowBelow` and `CurrentLong` follow the stage's width by themselves.
- The sizes scale with the user's lyrics size setting (`store.LyricsFontSize`, 32 = 1x).
- They apply to `config.LyricsStyleScroll` only. Alignment is still `store.LyricsAlign`, romanization on/off `store.LyricsRomanization`.
- With `SideInset: 24` the card's margins that cancel `stageMargin = 40` must become 24.

Phone:

```go
stage.PlaybackStageWith(store, nil, stage.StageOptions{
	Lyrics: stage.LyricsSizes{
		Line: 28, Current: 42, CurrentLong: 34, NarrowBelow: 384,
		Bold: true, RomanCurrentOnly: true, RomanSize: 17, RomanGap: 8, RomanColor: iconColor,
	},
	Transparent: true, SideInset: 24, NoToolbar: true, ReturnAfter: 4 * time.Second, MobileText: true,
})
```

iPad `Wide`: Line 26, Current 50, CurrentLong 40. iPad `Compact`: Line 24, Current 40, CurrentLong 32. Leave NarrowBelow 0 on both.

On iPad, `lyricsCard` cancels the old 40 pt inset with `MarginLeft(-stageMargin)`; with `SideInset: 24`, `stageMargin` must be 24.
Commits: see `git log -2 feat/lyric-line-sizes`.
