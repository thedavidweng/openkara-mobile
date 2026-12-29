export default {
  name: "OpenKara",
  identifier: "com.openkara.mobile",
  slug: "openkara-mobile",
  version: "0.0.1", // x-release-please-version
  ios: {
    minimumSystemVersion: "17.0",
    backgroundModes: ["audio"],
    infoPlist: {
      NSLocalNetworkUsageDescription: "Lets people nearby request songs from their phones.",
    },
  },
}
