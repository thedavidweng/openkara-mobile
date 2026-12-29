export default {
  name: "OpenKara",
  identifier: "com.openkara.mobile",
  slug: "openkara-mobile",
  version: "0.0.1", // x-release-please-version
  icon: "resources/icons/icon-ios-1024.png",
  ios: {
    darkIcon: "resources/icons/icon-ios-dark-1024.png",
    tintedIcon: "resources/icons/icon-ios-tinted-1024.png",
    minimumSystemVersion: "17.0",
    backgroundModes: ["audio"],
    infoPlist: {
      NSLocalNetworkUsageDescription: "Lets people nearby request songs from their phones.",
    },
  },
  android: {
    adaptiveIcon: { foreground: "resources/icons/icon-android-foreground-1024.png", background: "#000000" },
  },
}
