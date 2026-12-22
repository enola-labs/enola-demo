import Foundation

/// Hands the device's push token to the backend once per launch.
enum PushRegistration {
    static func registerIfNeeded() async {
        guard let token = UserDefaults.standard.string(forKey: "apnsToken") else { return }
        try? await APIClient.shared.send(AccountEndpoint.registerDevice(token: token))
    }
}
