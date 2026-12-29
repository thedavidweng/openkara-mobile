# Releasing to TestFlight

`.github/workflows/testflight.yml` builds the iOS app, signs it with MyGo and uploads it to TestFlight. It never submits the app to App Review: a person does that in App Store Connect.

**None of this has ever run.** It was written from the source of MyGo v1.0.0-beta.15 and from Apple's documentation. See [Status](#status).

File references below are to this repository, to `thedavidweng/openkara` v0.33.0 ("openkara") and to `github.com/egoist/mygo` v1.0.0-beta.15 ("MyGo").

## Set up, once

### 1. Decide

- The Apple Developer team is set: the App Store Connect record exists in one (step 3). Apple transfers an app to another team only after a version has been on the App Store, so the first release comes from this team, and whoever releases it needs access to it.
- The app name on the App Store is `OpenKara`, reserved by the record. The name under the icon is `name` in `mygo.config.ts`, now `OpenKara`; `main.go` and `internal/mobile/windows.go` name it too.
- The bundle ID stays `com.openkara.mobile`. It is registered.

### 2. Bundle ID (done)

Registered on 2026-12-29. For the record, how: in [Certificates, Identifiers & Profiles](https://developer.apple.com/account/resources) › Identifiers, register an App ID with the explicit bundle ID `com.openkara.mobile`. The app needs no capabilities today.

### 3. App Store Connect record (done)

Created on 2026-12-29 with the Apple ID 6853734220, the SKU `openkara-mobile` and the primary language English (U.S.). Its first version is called 1.0; make it match the version of the app before you submit. Nothing else is filled in. For the record, how: in [App Store Connect](https://appstoreconnect.apple.com) › Apps › New App, choose iOS, the name, a primary language, the bundle ID from step 2 and any SKU. The upload fails without this record.

Still to do: open TestFlight and create an internal testing group with automatic distribution, so testers get each build once Apple has processed it. Internal testers are users of the App Store Connect team. External testers need Apple's Beta App Review, which you start by hand.

### 4. Certificate and profile

1. Under Certificates, create an **Apple Distribution** certificate from a signing request made in Keychain Access on a Mac.
2. Install it on that Mac. In Keychain Access, export the certificate with its private key as a `.p12` with a password. A `.p12` made by OpenSSL 3 needs its `-legacy` option, or macOS may refuse it.
3. Under Profiles, create an **App Store Connect** distribution profile for `com.openkara.mobile` with that certificate, and download it.

Both expire after a year. Renew the profile whenever the certificate changes.

### 5. API key

In App Store Connect › Users and Access › Integrations › App Store Connect API, create a **team** key with the role Developer, the least that can upload. The `.p8` downloads only once. The key ID and the issuer ID are on the same page.

### 6. GitHub environment

In the repository's Settings › Environments, create `testflight` **before the first run**. If it does not exist, GitHub creates it without any protection.

- Required reviewers: whoever may release.
- Deployment branches and tags: only the branch `main` and the tags `v*`.

Put the settings in this environment, not in the repository, so that no other workflow can read them:

| Name | Kind | Value |
|---|---|---|
| `APPLE_TEAM_ID` | variable | the 10-character ID in the developer account › Membership details |
| `IOS_CERTIFICATE_P12_BASE64` | secret | the `.p12` of step 4, in base64 |
| `IOS_CERTIFICATE_PASSWORD` | secret | its password |
| `IOS_APPSTORE_PROFILE_BASE64` | secret | the `.mobileprovision` of step 4, in base64 |
| `ASC_API_KEY_ID` | secret | the key ID of step 5 |
| `ASC_API_ISSUER_ID` | secret | the issuer ID of step 5 |
| `ASC_API_KEY_P8` | secret | the text of the `.p8` file, not in base64 |

```sh
gh variable set APPLE_TEAM_ID --env testflight
base64 -i distribution.p12 | gh secret set IOS_CERTIFICATE_P12_BASE64 --env testflight
gh secret set IOS_CERTIFICATE_PASSWORD --env testflight
base64 -i appstore.mobileprovision | gh secret set IOS_APPSTORE_PROFILE_BASE64 --env testflight
gh secret set ASC_API_KEY_ID --env testflight
gh secret set ASC_API_ISSUER_ID --env testflight
gh secret set ASC_API_KEY_P8 --env testflight < AuthKey.p8
```

A run stops at its first step and names whatever is missing. The repository is public, and so are its logs: MyGo prints the name of the profile, the team ID and the name on the certificate. They hold no keys.

### 7. Release pull requests

`release-please.yml` is skipped until these exist in the repository, not in the environment:

| Name | Kind | Value |
|---|---|---|
| `RELEASE_APP_ID` | variable | the App ID of a GitHub App |
| `RELEASE_APP_PRIVATE_KEY` | secret | a private key generated on that App's settings page |

The App needs read and write access to Contents and Pull requests, and must be installed on this repository. The current owner's App is `thedavidweng-release`. A new owner makes one under Settings › Developer settings › GitHub Apps. The App is required: a release made with the default `GITHUB_TOKEN` starts no other workflow, so nothing would reach TestFlight.

`release-please.yml` calls a workflow in `thedavidweng/.github`, at a fixed commit. If the repository moves, copy that workflow or keep access to it.

## Release

1. Merge work to `main` with conventional commits. Release Please opens a pull request with the new version and the changelog.
2. Go through [Before a release](#before-a-release).
3. Merge that pull request. Release Please tags `vX.Y.Z` and publishes a GitHub release, which starts the TestFlight workflow.
4. Approve the run if the environment has reviewers. It builds, checks and uploads.
5. Wait for App Store Connect to process the build. Apple mails the team about problems, so a green run is not yet a usable build.
6. Install the build from TestFlight and check it on devices.

To upload without a new release:

```sh
gh workflow run testflight.yml --ref main     # the current main
gh workflow run testflight.yml --ref v1.2.3   # a release again
```

Any other branch or tag is refused, and the workflow has no pull request trigger. The upload goes to TestFlight only.

### Versions

- The version (`CFBundleShortVersionString`) is `version` in `mygo.config.ts`. Release Please raises it; do not edit it by hand. A `feat` raises the minor version, a `fix` the patch version, a breaking change the major version. A `Release-As: 1.0.0` line in a commit message sets it.
- App Store Connect takes only three numbers, so a version like `1.0.0-beta.1` is refused.
- No release exists yet, and `.release-please-manifest.json` says 0.0.1. Read the version in the first release pull request before you merge it.
- The build number (`CFBundleVersion`) is the workflow's run number and attempt, as `12.1`. It grows with every run and every retry. If you rename the workflow file or move to a new repository, the run number starts again at 1: raise the version before the next upload.
- Once a version is approved on the App Store, uploads need a higher one.

## Before a release

### Blockers today

- [ ] **No songs.** A release build starts with an empty library and has no import until [#4](https://github.com/thedavidweng/openkara-mobile/issues/4) is done. The sample library holds real covers and lyrics and must never ship. It is compiled in only with the build tag `sample`, which the workflow does not set. Never set `GOFLAGS=-tags=sample` for a release.
- [ ] **Unfinished tabs.** Online and Room only say that they come later. App Review may reject an app for that. Whether to hide them is a product decision.
- [ ] **Background audio is written, not verified.** On this branch the app asks for the `audio` background mode without importing MyGo's `plugins/backgroundaudio`, so sound uses the `ambient` session (MyGo `internal/mobile/ios/Sources/MyGoHost/Sound.swift:21`): from the source, a song stops in the background, obeys the silent switch and has no lock-screen controls. The branch `feat/background-audio` (b7ff6ae) fixes that but has never been compiled. Merge it before a release and test it on a device: App Review rejects background modes that an app does not use. Merging it conflicts with this branch in `mygo.config.ts`: keep neither `backgroundModes` nor `infoPlist`, as the plugin declares the mode itself.
- [ ] **A web server that nobody uses.** At every start openkara opens an HTTP server for AirPlay video on all IPv4 interfaces, on a random port (openkara `internal/app/runtime.go:213`, `internal/airplay/hls_server.go:39`). It serves only the app's AirPlay folder, which stays empty, because the mobile app offers no such output. This repository cannot turn it off: fix it in openkara.
- [ ] **Rights to the shared code.** The core comes from openkara, which is under the AGPL. [ADR 0001](adr/0001-license-the-mobile-edition-under-polyform-shield.md) relies on its copyright holder licensing it for this app. A new owner needs that license in writing.

### Permission texts

| Key | Today |
|---|---|
| `NSLocalNetworkUsageDescription` | Removed: its text described song requests from people nearby, which are not built. The web server above only listens, and [Apple says](https://developer.apple.com/documentation/technotes/tn3179-understanding-local-network-privacy) that listening for TCP connections needs no permission. Check on a device that no prompt appears. Restore the key with room hosting, [#5](https://github.com/thedavidweng/openkara-mobile/issues/5): `ios.infoPlist: { NSLocalNetworkUsageDescription: "Lets people nearby request songs from their phones." }`. |
| Microphone, camera, photos, contacts, location | No text, and none needed: no mobile screen asks for them. Openkara has microphone code, so add `NSMicrophoneUsageDescription` before any screen turns it on. |

### Launch screen

MyGo writes an empty `UILaunchScreen`: a blank screen in the system's background color, white or black. That is valid and close to the app's own background, `#ffffff` or `#0b0b0d`. `ios.launchScreen` can add an image and a color, but only one color for both light and dark, so it is not set.

### Privacy

When a song has no lyrics of its own and none saved, playing it sends its details to three services without asking (openkara `internal/ui/state/store_playback_cdg.go:53`, `internal/lyrics/service.go:404`):

| Service | Receives |
|---|---|
| `lrclib.net` | title, artist, album, duration |
| `api.lrc.cx` | title, artist, album |
| `api.amll.dev` | title, artist, album |

Songs whose saved lyrics came from an online search without word timing may be looked up again. Each request carries a random ID that is not kept, and each service sees the IP address. The app has no analytics, ads or crash reporting.

The product owner decided to declare this as collected data. Use the same answers in all three places:

| Question | Answer |
|---|---|
| Type | Usage Data › Product Interaction. Apple's definition names "music listening data"; Other Usage Data is for what no other type covers |
| Purpose | App Functionality only |
| Linked to the user | No |
| Used for tracking | No |

- [ ] The new team has read the terms of use of `lrclib.net`, `api.lrc.cx` and `api.amll.dev`, and they allow this use.
- [ ] The privacy policy, the privacy answers in App Store Connect and `ios/PrivacyInfo.xcprivacy` say the same. **Change all three together, never one alone.** The mobile text of the policy is on the branch `docs/ios-privacy-support` of openkara, neither merged nor published. App Store Connect needs its URL.
- [ ] All three are checked again when [#4](https://github.com/thedavidweng/openkara-mobile/issues/4) (import), [#5](https://github.com/thedavidweng/openkara-mobile/issues/5) (rooms) and [#8](https://github.com/thedavidweng/openkara-mobile/issues/8) (online sources) are done.

`ios/PrivacyInfo.xcprivacy` replaces the manifest that MyGo generates from the APIs a build uses, so its API reasons are now kept by hand:

| API | Reason | Used by |
|---|---|---|
| File timestamps | `C617.1` | `stat` on files in the app's container. Import (#4) may also need `3B52.1`, for files the user picks |
| System boot time | `35F9.1` | the clock of Go's runtime |
| Disk space | `E174.1` | SQLite, which calls `statfs` to learn the type of file system. This is MyGo's reason for it. No listed reason describes that use exactly |

After adding a dependency, compare with MyGo's own list: on a Mac, move the file away, build, and read `PrivacyInfo.xcprivacy` in the app. Apple refuses uploads that use such an API without a reason.

### Export compliance

Not settled. Whoever submits the app decides, before the first upload, since each build carries the answer. MyGo sets `ITSAppUsesNonExemptEncryption` to `false` by default (`cmd/mygo/ios.go:345`), and this repository has not changed it. That default is not a legal opinion.

The app does use standard encryption that is not Apple's:

- Go's own TLS, for the lyrics lookups (openkara `internal/lyrics/http_clients.go`).
- AES and RSA, compiled in through openkara's `internal/app` for features mobile does not offer yet (`internal/sourcehost/crypto_bridge.go`, `internal/catalog/offline.go`), and TLS certificates for rooms (`internal/phone/cert.go`).

It has no encryption of its own design. `go-crypto`, listed in `go.mod`, is not in the app: only MyGo's command line tool uses it.

- [ ] Someone responsible has read [Apple's table](https://developer.apple.com/help/app-store-connect/reference/app-information/export-compliance-documentation-for-encryption). It asks for a French encryption declaration when an app uses standard algorithms that are not part of Apple's system and is distributed in France.
- [ ] They have also decided whether a [yearly self-classification report](https://developer.apple.com/documentation/security/complying-with-encryption-export-regulations) to the US government is due.
- [ ] If the answer is not `false`, an `ios.infoPlist` in `mygo.config.ts` sets `ITSAppUsesNonExemptEncryption`, and `ITSEncryptionExportComplianceCode` once Apple gives a code.

### On a device

Use the TestFlight build, on the slowest supported iPhone and an iPad, with iOS 17 and the newest version:

- [ ] It installs, starts and is usable within 1 s of a cold start.
- [ ] Settings › About shows the version of the release.
- [ ] The icon is right in light, dark and tinted appearance. The launch screen does not flash.
- [ ] No permission prompt appears on the first start.
- [ ] A song sounds within 0.2 s of a tap, and all its stems play.
- [ ] Sound behaves as intended with the silent switch on, in the background, with the screen locked, and after a call or unplugged headphones.
- [ ] Lyrics follow the song. Without a network the app still plays and shows saved lyrics.
- [ ] A list of 5,000 songs and word-timed lyrics scroll without dropped frames.
- [ ] Rotation, Split View, VoiceOver and every language work.
- [ ] An update over the previous build keeps the library and the settings.

## Status

| Part | State |
|---|---|
| The TestFlight workflow | never run. Neither `arbitre` nor `zizmor` has checked it, so the workflow lint may still complain |
| A signed device build of this app | never made. CI builds for the simulator only |
| `mygo publish -platform ios` | never run for this app |
| `ios/PrivacyInfo.xcprivacy` | parses as a property list. Never in a build, never seen by Apple. Its API list comes from reading source |
| Bundle ID and App Store Connect record | exist since 2026-12-29 (Apple ID 6853734220). No build, listing text, price or questionnaire |
| Distribution certificate, profile and API key for this workflow | not made |
| The `testflight` environment and its settings | do not exist |
| `RELEASE_APP_ID`, `RELEASE_APP_PRIVATE_KEY` | not set. Release Please has always been skipped |
| Privacy policy | mobile text written on openkara's branch `docs/ios-privacy-support`; not merged, not published |
| Export compliance | not decided |

If the first upload is refused over `keychain-access-groups`, look at MyGo's signing first. It copies the profile's entitlements and replaces the wildcard only in `application-identifier` (`cmd/mygo/ios.go`, `signingEntitlements`), so `TEAMID.*` may remain in that group. Whether Apple accepts this is not known.
