import SwiftUI

struct AccountView: View {
    @State private var account: Account?

    var body: some View {
        Form {
            if let account {
                LabeledContent("Name", value: account.name)
                LabeledContent("Email", value: account.email)
                LabeledContent("Phone", value: account.phone)
            }
        }
        .navigationTitle("Account")
        .task { account = try? await APIClient.shared.send(AccountEndpoint.get) }
    }
}
