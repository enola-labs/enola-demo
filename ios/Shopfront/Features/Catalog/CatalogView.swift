import SwiftUI

struct CatalogView: View {
    @State private var products: [Product] = []

    var body: some View {
        List(products) { product in
            NavigationLink(value: product.id) {
                HStack {
                    Text(product.name)
                    Spacer()
                    Text(formatPrice(product.priceCents))
                }
            }
        }
        .navigationTitle("Shop")
        .navigationDestination(for: String.self) { ProductView(productID: $0) }
        .task { products = (try? await APIClient.shared.send(CatalogEndpoint.list)) ?? [] }
    }
}

struct ProductView: View {
    let productID: String
    @State private var product: Product?

    var body: some View {
        VStack(alignment: .leading, spacing: 12) {
            if let product {
                Text(product.name).font(.title)
                Text(product.description)
                Text(formatPrice(product.priceCents))
                Button("Add to cart") {
                    Task { try? await CartStore.add(productId: product.id) }
                }
            } else {
                ProgressView()
            }
        }
        .padding()
        .task { product = try? await APIClient.shared.send(CatalogEndpoint.product(id: productID)) }
    }
}
