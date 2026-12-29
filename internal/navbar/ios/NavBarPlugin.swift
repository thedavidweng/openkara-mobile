import UIKit

final class NavBarPlugin: MyGoPlugin {
    func call(_ method: String, _ args: [String: Any], _ reply: @escaping PluginReply) {
        guard method == "hide" else {
            return reply(.failure(PluginFailure("NoMethod", method)))
        }
        guard let stack = navigation(in: PluginHost.window?.rootViewController),
              stack.viewControllers.count > 1, let page = stack.topViewController else {
            return reply(.failure(PluginFailure("NoPage", "no page over another on screen")))
        }
        if !page.children.contains(where: { $0 is BarHider }) {
            let hider = BarHider()
            page.addChild(hider)
            hider.view.frame = .zero
            hider.view.isHidden = true
            page.view.addSubview(hider.view)
            hider.didMove(toParent: page)
        }
        stack.setNavigationBarHidden(true, animated: false)
        reply(.success(nil))
    }

    private func navigation(in controller: UIViewController?) -> UINavigationController? {
        if let stack = controller as? UINavigationController { return stack }
        if let tabs = controller as? UITabBarController { return navigation(in: tabs.selectedViewController) }
        for child in controller?.children ?? [] {
            if let stack = navigation(in: child) { return stack }
        }
        return nil
    }
}

/// Lives in a page to hear when it shows: MyGo then shows the bar again, and
/// UIKit takes no swipe back while the bar is hidden.
private final class BarHider: UIViewController, UIGestureRecognizerDelegate {
    private weak var swipe: UIGestureRecognizer?
    private weak var usual: UIGestureRecognizerDelegate?

    override func viewWillAppear(_ animated: Bool) {
        super.viewWillAppear(animated)
        navigationController?.setNavigationBarHidden(true, animated: animated)
    }

    override func viewDidAppear(_ animated: Bool) {
        super.viewDidAppear(animated)
        navigationController?.setNavigationBarHidden(true, animated: false)
        guard let swipe = navigationController?.interactivePopGestureRecognizer, swipe.delegate !== self else { return }
        self.swipe = swipe
        usual = swipe.delegate
        swipe.delegate = self
    }

    override func viewDidDisappear(_ animated: Bool) {
        super.viewDidDisappear(animated)
        if let swipe, swipe.delegate === self { swipe.delegate = usual }
    }

    func gestureRecognizerShouldBegin(_ gesture: UIGestureRecognizer) -> Bool {
        (navigationController?.viewControllers.count ?? 0) > 1
    }
}
