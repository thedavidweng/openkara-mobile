# OpenKara for phones and tablets

The mobile edition of [OpenKara](https://github.com/thedavidweng/openkara), a karaoke app. iOS and iPadOS come first. Android follows from the same code.

The handover notes for the team taking over are in [docs/handover](docs/handover/README.md) (in Chinese).

It is at an early stage: it lists the songs and playlists of a library, finds songs, plays them and shows their lyrics. A phone has tabs, a tablet shows the list beside the lyrics. There is no release yet. Planned work is in the [issues](https://github.com/thedavidweng/openkara-mobile/issues).

## Run it

You need [mise](https://mise.jdx.dev), and a Mac with Xcode for iOS. Clone `openkara` next to this repository to get the sample library. Its audio is silent. With ffmpeg installed, One Last Kiss plays a test tone for each stem.

```sh
mise trust
mise install
mise run dev:ios                  # simulator, with the sample library
mise run dev:ios -device <udid>   # a connected iPhone or iPad
mise run gate                     # format, build, test and lint
```

Signing for a device needs an unlocked keychain, so run that command in a terminal on the Mac, not over SSH.

## How it is built

Playback, lyrics, libraries and the lyrics stage come from the desktop repository, at the version in `go.mod`. This repository holds the mobile screens and app packaging. To try a change to the shared code before its release:

```sh
go work init . ../openkara
```

## License

[PolyForm Shield 1.0.0](LICENSE). You may read, change and use the code, but not to build a product that competes with it. The desktop app has its own open source license. Contributions need the [contributor agreement](CLA.md).
