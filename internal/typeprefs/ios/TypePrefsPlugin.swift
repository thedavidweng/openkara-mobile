import UIKit

final class TypePrefsPlugin: MyGoPlugin {
    private let key = "OpenKara.textSizeChoice"
    private var observer: NSObjectProtocol?

    func call(_ method: String, _ args: [String: Any], _ reply: @escaping PluginReply) {
        switch method {
        case "watch":
            if observer == nil {
                observer = NotificationCenter.default.addObserver(
                    forName: UIContentSizeCategory.didChangeNotification, object: nil, queue: .main
                ) { [weak self] note in
                    let size = note.userInfo?[UIContentSizeCategory.newValueUserInfoKey] as? UIContentSizeCategory
                    self?.publish(size)
                }
            }
            publish(nil)
        case "save":
            guard let value = args["choice"] as? Int, (0...12).contains(value) else {
                return reply(.failure(PluginFailure("InvalidChoice")))
            }
            UserDefaults.standard.set(value, forKey: key)
        default:
            return reply(.failure(PluginFailure("NoMethod", method)))
        }
        reply(.success(nil))
    }

    private func publish(_ size: UIContentSizeCategory?) {
        let system = size ?? UIApplication.shared.preferredContentSizeCategory
        let sizes: [UIContentSizeCategory] = [
            .extraSmall, .small, .medium, .large, .extraLarge, .extraExtraLarge, .extraExtraExtraLarge,
            .accessibilityMedium, .accessibilityLarge, .accessibilityExtraLarge,
            .accessibilityExtraExtraLarge, .accessibilityExtraExtraExtraLarge,
        ]
        // Keep these roles in the same order as typeprefs.Metrics.
        let styles: [UIFont.TextStyle] = [.caption2, .caption1, .footnote, .subheadline, .callout, .body, .title3, .title2, .title1, .largeTitle]
        let scales = sizes.map { category in
            let traits = UITraitCollection(preferredContentSizeCategory: category)
            return styles.map { style in
                let metrics = UIFontMetrics(forTextStyle: style)
                return metrics.scaledValue(for: 1000, compatibleWith: traits) / 1000
            }
        }
        PluginHost.emit("typeprefs", "metrics", [
            "choice": UserDefaults.standard.integer(forKey: key),
            "system": (sizes.firstIndex(of: system) ?? 3) + 1,
            "scales": scales,
        ])
    }
}
