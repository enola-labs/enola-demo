import SwiftUI

@main
struct ShopfrontApp: App {
    @State private var session = SessionStore()

    var body: some Scene {
        WindowGroup {
            if session.isSignedIn {
                TabView {
                    NavigationStack { CatalogView() }.tabItem { Label("Shop", systemImage: "bag") }
                    NavigationStack { CartView() }.tabItem { Label("Cart", systemImage: "cart") }
                    NavigationStack { OrdersView() }.tabItem { Label("Orders", systemImage: "shippingbox") }
                    NavigationStack { AccountView() }.tabItem { Label("Account", systemImage: "person") }
                }
                .task { await PushRegistration.registerIfNeeded() }
            } else {
                LoginView(session: session)
            }
        }
    }
}
