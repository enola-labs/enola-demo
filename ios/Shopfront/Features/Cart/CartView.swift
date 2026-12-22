import SwiftUI

enum CartStore {
    static func load() async throws -> Cart {
        try await APIClient.shared.send(CartEndpoint.get)
    }

    static func add(productId: String, quantity: Int = 1) async throws {
        let _: Cart = try await APIClient.shared.send(CartEndpoint.add(productId: productId, quantity: quantity))
    }

    static func remove(itemId: String) async throws -> Cart {
        try await APIClient.shared.send(CartEndpoint.remove(itemId: itemId))
    }
}

struct CartView: View {
    @State private var cart: Cart?
    @State private var placed: Order?

    var body: some View {
        List {
            ForEach(cart?.items ?? []) { item in
                Text("\(item.productId) x \(item.quantity)")
                    .swipeActions {
                        Button("Remove", role: .destructive) {
                            Task { cart = try? await CartStore.remove(itemId: item.id) }
                        }
                    }
            }
            Button("Place order") {
                Task {
                    placed = try? await APIClient.shared.send(OrdersEndpoint.place)
                    cart = try? await CartStore.load()
                }
            }
            .disabled(cart?.items?.isEmpty ?? true)
        }
        .navigationTitle("Cart")
        .task { cart = try? await CartStore.load() }
        .sheet(item: $placed) { OrderView(orderID: $0.id) }
    }
}
