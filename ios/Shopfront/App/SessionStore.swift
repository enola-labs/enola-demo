import Observation
import SwiftUI

@MainActor
@Observable
final class SessionStore {
    private(set) var isSignedIn = false

    func signIn(email: String) async throws {
        let session: Session = try await APIClient.shared.send(AuthEndpoint.login(email: email))
        APIClient.shared.token = session.token
        isSignedIn = true
    }
}

struct LoginView: View {
    let session: SessionStore
    @State private var email = "ada@example.com"
    @State private var error: String?

    var body: some View {
        Form {
            TextField("Email", text: $email)
            Button("Sign in") {
                Task {
                    do { try await session.signIn(email: email) } catch { self.error = "\(error)" }
                }
            }
            if let error { Text(error).foregroundStyle(.red) }
        }
    }
}
