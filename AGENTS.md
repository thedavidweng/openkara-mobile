# openkara-mobile

OpenKara for phones and tablets: Go with MyGo native UI. iOS and iPadOS 17+ first, Android from the same code.

- Standards baseline: `thedavidweng/home` (`docs/standards.md`).
- Local adapters: [domain](docs/agents/domain.md) · [issue tracker](docs/agents/issue-tracker.md) · [triage labels](docs/agents/triage-labels.md).
- Terms (Host, Guest, Audience Stage) and the split between editions: `GLOSSARY.md` and ADR 0063 and 0064 in `thedavidweng/openkara`.
- Keep the module path `github.com/thedavidweng/openkara/mobile`. Go allows imports of `openkara/internal/...` only under that path, so a rename breaks the build.
- Shared behavior (playback, lyrics, libraries, the audience stage) is fixed in `openkara`, never copied here. This repository owns navigation and screens in `internal/mobile`.
- Navigation uses the system's own: `mygo.NewTabs`, `Window.Push`, `mygo.PresentSheet`. Never embed a web page.
- Touch targets are at least 44 pt. Long lists use `ui.List`, which builds only the rows on screen.
- Never commit `sample/`: it holds real covers and lyrics. `mise run sample` copies it for the `sample` build tag.
- Targets on the slowest supported devices: usable within 1 s of a cold start, sound within 0.2 s of a tap on a local song, no dropped frames in a list of 5,000 songs or in word-timed lyrics.
