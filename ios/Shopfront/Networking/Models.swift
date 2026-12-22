import Foundation

struct Product: Codable, Identifiable, Hashable, Sendable {
    let id: String
    let name: String
    let description: String
    let priceCents: Int
    let stock: Int
}

struct CartItem: Codable, Identifiable, Hashable, Sendable {
    let id: String
    let productId: String
    let quantity: Int
}

struct Cart: Codable, Sendable {
    let userId: String
    let items: [CartItem]?
}

struct Order: Codable, Identifiable, Hashable, Sendable {
    let id: String
    let items: [CartItem]
    let totalCents: Int
    let status: String
    let placedAt: Date
}

struct Account: Codable, Sendable {
    let userId: String
    let email: String
    let name: String
    let phone: String
}

struct Session: Codable, Sendable {
    let token: String
    let userId: String
}

func formatPrice(_ cents: Int) -> String {
    (Double(cents) / 100).formatted(.currency(code: "EUR"))
}
