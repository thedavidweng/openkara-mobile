import UIKit

final class TabBarPlugin: MyGoPlugin {
    func call(_ method: String, _ args: [String: Any], _ reply: @escaping PluginReply) {
        guard let tabs = tabBarController(in: PluginHost.window?.rootViewController) else {
            return reply(.failure(PluginFailure("NoTabs", "no tab bar on screen")))
        }
        if method == "sheet", let visible = args["visible"] as? Bool {
            tabs.tabBar.alpha = visible ? 0 : 1
            tabs.tabBar.isUserInteractionEnabled = !visible
            return reply(.success(nil))
        }
        guard method == "finish", let titles = args["titles"] as? [String] else {
            return reply(.failure(PluginFailure("NoMethod", method)))
        }
        tabs.tabBar.tintColor = UIColor { $0.userInterfaceStyle == .dark ? .white : .black }
        for (tab, title) in zip(tabs.viewControllers ?? [], titles) {
            tab.tabBarItem.title = title
            tab.tabBarItem.accessibilityLabel = title
        }
        reply(.success(nil))
    }

    private func tabBarController(in controller: UIViewController?) -> UITabBarController? {
        if let tabs = controller as? UITabBarController { return tabs }
        for child in controller?.children ?? [] {
            if let tabs = tabBarController(in: child) { return tabs }
        }
        return nil
    }
}
