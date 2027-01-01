import AuthenticationServices
import Security
import UIKit

final class DriveAuthPlugin: NSObject, MyGoPlugin, ASWebAuthenticationPresentationContextProviding {
    private var session: ASWebAuthenticationSession?
    private var request: String?
    private var pending: PluginReply?
    private var window: UIWindow?
    private let storage = DispatchQueue(label: "com.openkara.mobile.driveauth")

    func presentationAnchor(for session: ASWebAuthenticationSession) -> ASPresentationAnchor {
        window!
    }

    func call(_ method: String, _ args: [String: Any], _ reply: @escaping PluginReply) {
        guard let id = Bundle.main.object(forInfoDictionaryKey: "OpenKaraDriveClientID") as? String else {
            return reply(.failure(PluginFailure("config")))
        }
        let value = args["value"] as? String ?? ""
        switch method {
        case "client": reply(.success(id))
        case "open":
            guard session == nil, let anchor = PluginHost.window, let url = URL(string: value),
                  url.scheme == "https", url.host == "accounts.google.com" else {
                return reply(.failure(PluginFailure("auth")))
            }
            window = anchor
            request = value
            pending = reply
            let scheme = id.components(separatedBy: ".").reversed().joined(separator: ".")
            let browser = ASWebAuthenticationSession(url: url, callbackURLScheme: scheme) { callback, error in
                DispatchQueue.main.async {
                    guard self.request == value else { return }
                    if let callback, error == nil {
                        self.finish(.success(callback.absoluteString))
                    } else if (error as? ASWebAuthenticationSessionError)?.code == .canceledLogin {
                        self.finish(.failure(PluginFailure("cancel")))
                    } else {
                        self.finish(.failure(PluginFailure((error as NSError?)?.domain == NSURLErrorDomain ? "offline" : "auth")))
                    }
                }
            }
            session = browser
            browser.presentationContextProvider = self
            if !browser.start() { finish(.failure(PluginFailure("auth"))) }
        case "cancel":
            if request == value {
                session?.cancel()
                finish(.failure(PluginFailure("cancel")))
            }
            reply(.success(nil))
        default:
            storage.async { reply(Self.keychain(method, id, value)) }
        }
    }

    private func finish(_ result: Result<Any?, PluginFailure>) {
        let reply = pending
        pending = nil
        session = nil
        window = nil
        request = nil
        reply?(result)
    }

    private static func keychain(_ method: String, _ id: String, _ value: String) -> Result<Any?, PluginFailure> {
        var query: [String: Any] = [
            kSecClass as String: kSecClassGenericPassword,
            kSecAttrService as String: "com.openkara.mobile.drive.refresh",
            kSecAttrAccount as String: id,
        ]
        let failure: Result<Any?, PluginFailure> = .failure(PluginFailure("auth"))
        switch method {
        case "read":
            query[kSecReturnData as String] = true
            var item: CFTypeRef?
            let status = SecItemCopyMatching(query as CFDictionary, &item)
            if status == errSecItemNotFound { return .success("") }
            guard status == errSecSuccess, let data = item as? Data,
                  let token = String(data: data, encoding: .utf8) else { return failure }
            return .success(token)
        case "save":
            let attributes: [String: Any] = [
                kSecValueData as String: Data(value.utf8),
                kSecAttrAccessible as String: kSecAttrAccessibleWhenUnlockedThisDeviceOnly,
            ]
            var status = SecItemUpdate(query as CFDictionary, attributes as CFDictionary)
            if status == errSecItemNotFound {
                query.merge(attributes) { _, new in new }
                status = SecItemAdd(query as CFDictionary, nil)
            }
            return status == errSecSuccess ? .success("") : failure
        case "delete":
            let status = SecItemDelete(query as CFDictionary)
            return status == errSecSuccess || status == errSecItemNotFound ? .success("") : failure
        default: return failure
        }
    }
}
