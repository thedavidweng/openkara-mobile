import UIKit

final class NavBarPlugin: MyGoPlugin {
    private var waiting: NextPage?

    func call(_ method: String, _ args: [String: Any], _ reply: @escaping PluginReply) {
        guard let stack = navigation(in: PluginHost.window?.rootViewController) else {
            return reply(.failure(PluginFailure("NoStack", "no pages on screen")))
        }
        switch method {
        case "hideNext":
            waiting?.stop()
            waiting = NextPage(stack)
        case "settle":
            settle(stack)
            stack.transitionCoordinator?.animate(alongsideTransition: nil) { [weak self] _ in self?.settle(stack) }
        default:
            return reply(.failure(PluginFailure("NoMethod", method)))
        }
        reply(.success(nil))
    }

    private func settle(_ stack: UINavigationController) {
        guard let page = stack.topViewController?.view else { return }
        page.setNeedsLayout()
        page.layoutIfNeeded()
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

/// Stands in for the stack's delegate until a page is pushed, so that the page
/// comes in without the bar.
private final class NextPage: NSObject, UINavigationControllerDelegate {
    private weak var stack: UINavigationController?
    private weak var usual: UINavigationControllerDelegate?
    private let depth: Int

    init(_ stack: UINavigationController) {
        self.stack = stack
        usual = stack.delegate
        depth = stack.viewControllers.count
        super.init()
        stack.delegate = self
    }

    func stop() {
        if let stack, stack.delegate === self { stack.delegate = usual }
    }

    func navigationController(_ stack: UINavigationController, willShow page: UIViewController, animated: Bool) {
        if stack.viewControllers.count > depth {
            let hider = BarHider()
            page.addChild(hider)
            hider.view.frame = .zero
            hider.view.isHidden = true
            page.view.addSubview(hider.view)
            hider.didMove(toParent: page)
            stack.setNavigationBarHidden(true, animated: animated)
        }
        stop()
        usual?.navigationController?(stack, willShow: page, animated: animated)
    }
}

/// Lives in a page to hear when it shows: MyGo then shows the bar again, and
/// UIKit takes no swipe back while the bar is hidden.
private final class BarHider: UIViewController, UIGestureRecognizerDelegate {
    private static let edge: CGFloat = 32
    private var swipes: [(swipe: UIGestureRecognizer, usual: UIGestureRecognizerDelegate?)] = []

    override func viewWillAppear(_ animated: Bool) {
        super.viewWillAppear(animated)
        navigationController?.setNavigationBarHidden(true, animated: animated)
    }

    override func viewDidAppear(_ animated: Bool) {
        super.viewDidAppear(animated)
        guard let stack = navigationController else { return }
        stack.setNavigationBarHidden(true, animated: false)
        var found = [stack.interactivePopGestureRecognizer]
        if #available(iOS 26.0, *) { found.append(stack.interactiveContentPopGestureRecognizer) }
        for swipe in found.compactMap({ $0 }) where swipe.delegate !== self {
            swipes.append((swipe, swipe.delegate))
            swipe.delegate = self
        }
    }

    override func viewDidDisappear(_ animated: Bool) {
        super.viewDidDisappear(animated)
        for (swipe, usual) in swipes where swipe.delegate === self { swipe.delegate = usual }
        swipes = []
    }

    func gestureRecognizerShouldBegin(_ gesture: UIGestureRecognizer) -> Bool {
        (navigationController?.viewControllers.count ?? 0) > 1
    }

    /// From the edge only, or the sliders could not be dragged.
    func gestureRecognizer(_ gesture: UIGestureRecognizer, shouldReceive touch: UITouch) -> Bool {
        touch.location(in: gesture.view).x < Self.edge
    }
}
