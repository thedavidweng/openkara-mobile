// Public iOS OAuth client registered for com.openkara.mobile.
const driveClient = process.env.OPENKARA_GOOGLE_IOS_CLIENT_ID?.trim()
const driveConfig = driveClient && /^[0-9]+-[a-z0-9]+\.apps\.googleusercontent\.com$/.test(driveClient) ? {
  OpenKaraDriveClientID: driveClient,
  CFBundleURLTypes: [{ CFBundleURLSchemes: [driveClient.split(".").reverse().join(".")] }],
} : {}

export default {
  name: "OpenKara",
  identifier: "com.openkara.mobile",
  slug: "openkara-mobile",
  version: "1.0", // x-release-please-version
  icon: "resources/icons/icon-ios-1024.png",
  ios: {
    buildNumber: "2",
    darkIcon: "resources/icons/icon-ios-dark-1024.png",
    tintedIcon: "resources/icons/icon-ios-tinted-1024.png",
    minimumSystemVersion: "17.0",
    backgroundModes: ["audio"],
    infoPlist: {
      ...driveConfig,
      CFBundleLocalizations: [
        "en", "de", "es", "fr", "id", "it", "ja", "ko", "nl", "pl",
        "pt-BR", "ru", "th", "tr", "vi", "zh-Hans", "zh-Hant",
      ],
      UIPrefersShowingLanguageSettings: true,
      NSLocalNetworkUsageDescription: "Lets people nearby request songs from their phones.",
    },
  },
  android: {
    adaptiveIcon: { foreground: "resources/icons/icon-android-foreground-1024.png", background: "#000000" },
  },
}
