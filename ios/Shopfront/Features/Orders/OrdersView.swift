import SwiftUI

struct OrdersView: View {
    @State private var orders: [Order] = []

    var body: some View {
        List(orders) { order in
            NavigationLink(order.id, value: order.id)
        }
        .navigationTitle("Orders")
        .navigationDestination(for: String.self) { OrderView(orderID: $0) }
        .task { orders = (try? await APIClient.shared.send(OrdersEndpoint.list)) ?? [] }
    }
}

struct OrderView: View {
    let orderID: String
    @State private var order: Order?

    var body: some View {
        VStack {
            if let order {
                Text("Order \(order.id)").font(.title)
                Text("\(order.status), \(formatPrice(order.totalCents))")
            } else {
                ProgressView()
            }
        }
        .task { order = try? await APIClient.shared.send(OrdersEndpoint.order(id: orderID)) }
    }
}
