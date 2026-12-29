# App Store listing

What to enter in App Store Connect, and how to submit. Building, signing and uploading are in [release.md](https://github.com/thedavidweng/openkara-mobile/blob/chore/ios-release/docs/release.md).

This repository is public. Never commit keys, certificates, provisioning profiles, or the name, phone number and email of the App Review contact.

## Store text

The text is in `store/`, in English (U.S.) and Simplified Chinese. Edit it there, then send it to App Store Connect with [`asc`](https://github.com/rudrankriyam/App-Store-Connect-CLI).

| Path | Contents | Send it? |
|---|---|---|
| `store/metadata/` | Name, privacy policy URL, categories | Any time |
| `store/pending/` | The complete text: the above, and subtitle, description, keywords, promotional text and support URL | **Not yet.** It describes features that are not done |
| `store/testflight.md` | Text for testers | Paste by hand. Unfinished lines are marked |

What `store/pending/` waits for:

| Text | Waits for |
|---|---|
| Subtitle, first line of the description, "Bring your own songs", "Good to know" | Import, [#4](https://github.com/thedavidweng/openkara-mobile/issues/4) |
| "Make it fit your voice", turning the vocals down, and the keywords about stems and key | The singing page and the sound panel, [#3](https://github.com/thedavidweng/openkara-mobile/issues/3) |
| Support URL | The support page, which is not published yet |

When all of that is in the build, compare every sentence with the app. Then replace the first folder with the second, check, and send:

```sh
rm -r store/metadata && mv store/pending store/metadata
asc metadata validate --dir store/metadata
asc metadata push --app 6853734220 --version 1.0 --platform IOS --dir store/metadata --include localizations,categories --dry-run
asc metadata push --app 6853734220 --version 1.0 --platform IOS --dir store/metadata --include localizations,categories
```

The folder `version/1.0` must have the name of the version in App Store Connect. Rename it when the version changes.

- There is no "What's New" text: a first version has no such field.
- Limits: name and subtitle 30 characters, promotional text 170, description 4,000, keywords 100 bytes. A Chinese character takes 3 bytes.
- Keep the sentence that asks people to use music they have the right to use.
- Do not name real artists or songs.

## App information

| Field | Value |
|---|---|
| Apple ID | 6853734220 |
| Bundle ID | `com.openkara.mobile`. It cannot change once a build is uploaded |
| SKU | `openkara-mobile` |
| Primary language | English (U.S.) |
| Category | Music. Second, optional: Entertainment |
| Version | 1.0 in App Store Connect. The version in `mygo.config.ts` must be the same at submission |
| Privacy policy URL | `https://openkara.blahaj.uk/privacy` |
| Support URL | `https://openkara.blahaj.uk/support/` |
| Sign-in required | No. The app has no accounts |
| Copyright | Not decided: the year and the name of the rights holder |
| Price | Not decided. The app has no in-app purchases |
| Content rights | The app shows third-party content: Yes, because it fetches lyrics |
| EU trader status | The Account Holder answers |
| Export compliance | See [release.md](https://github.com/thedavidweng/openkara-mobile/blob/chore/ios-release/docs/release.md#export-compliance) |

Both URLs must open, and the policy must cover the mobile app, before submission.

## Age rating

Answer "None" or "No" to everything. The expected result is the lowest rating.

- Profanity: the app has none of its own, but lyrics found online may. Choose "Infrequent" to be careful.
- User-generated content and messaging: No today. Answer again when rooms ([#5](https://github.com/thedavidweng/openkara-mobile/issues/5)) are done.
- Made for Kids: No.

## App privacy

Choose "Yes, we collect data", then only this:

| Question | Answer |
|---|---|
| Type | Usage Data › Product Interaction |
| Purpose | App Functionality |
| Linked to the user | No |
| Used for tracking | No |

It covers the song details sent to look up lyrics. The privacy policy and `ios/PrivacyInfo.xcprivacy` must say the same. Details are in [release.md](https://github.com/thedavidweng/openkara-mobile/blob/chore/ios-release/docs/release.md#privacy).

## Screenshots

| Device | Size | Needed |
|---|---|---|
| iPhone, 6.9-inch | 1320 × 2868 | Yes. Apple scales it down for smaller iPhones |
| iPad, 13-inch | 2064 × 2752, or 2752 × 2064 in landscape | Yes, because the app runs on iPad |
| iPhone Duo | Outside 1398 × 2034, inside 2007 × 2853 | From April 2027, for apps built with the iOS 27.1 SDK or later |

- One to ten for each size, PNG or JPEG, without transparency.
- Show the real app. Replace every mock-up in the templates with a capture from a build.
- Use songs in the public domain and your own covers. Never use the songs of `sample/`.
- Capture the English set with the app in English.

Apple's list: [screenshot specifications](https://developer.apple.com/help/app-store-connect/reference/app-information/screenshot-specifications/).

## Notes for App Review

The reviewer has no songs, so give them one to import. Both the song and its recording must be free to use. Adapt this once import is done:

> OpenKara plays karaoke from songs the user already owns. No account is needed.
> To try it: download the sample library at [link], open OpenKara, choose Import, and select the folder. Then tap the song to play it with lyrics.

Whoever submits enters the contact details in App Store Connect.

## Steps

1. Finish "Before a release" in [release.md](https://github.com/thedavidweng/openkara-mobile/blob/chore/ios-release/docs/release.md#before-a-release).
2. Upload a build. Each one needs a higher build number than the last.
3. Test it on devices with an internal TestFlight group. An external group first needs Apple's beta review.
4. Move `store/pending` into place and send the store text. Enter the app information, age rating and privacy answers, and upload the screenshots.
5. Choose the manual release, so that you pick the day after approval.
6. Submit for review.
