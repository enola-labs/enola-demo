import Foundation

struct LoginBody: Encodable { let email: String }
struct AddItemBody: Encodable { let productId: String; let quantity: Int }
struct DeviceBody: Encodable { let token: String; let platform: String }

enum AuthEndpoint: APIEndpoint {
    case login(email: String)
}

extension AuthEndpoint {
    var urlPathComponent: String {
        switch self { case .login: return "auth/login" }
    }
    var method: HTTPMethod {
        switch self { case .login: return .post }
    }
    var body: Encodable? {
        switch self { case .login(let email): return LoginBody(email: email) }
    }
}

enum CatalogEndpoint: APIEndpoint {
    case list
    case product(id: String)
}

extension CatalogEndpoint {
    var urlPathComponent: String {
        switch self {
        case .list: return "products"
        case .product(let id): return "products/\(id)"
        }
    }
    var method: HTTPMethod {
        switch self { case .list, .product: return .get }
    }
}

enum CartEndpoint: APIEndpoint {
    case get
    case add(productId: String, quantity: Int)
    case remove(itemId: String)
}

extension CartEndpoint {
    var urlPathComponent: String {
        switch self {
        case .get: return "cart"
        case .add: return "cart/items"
        case .remove(let itemId): return "cart/items/\(itemId)"
        }
    }
    var method: HTTPMethod {
        switch self {
        case .get: return .get
        case .add: return .post
        case .remove: return .delete
        }
    }
    var body: Encodable? {
        switch self {
        case .add(let productId, let quantity): return AddItemBody(productId: productId, quantity: quantity)
        default: return nil
        }
    }
}

enum OrdersEndpoint: APIEndpoint {
    case list
    case place
    case order(id: String)
}

extension OrdersEndpoint {
    var urlPathComponent: String {
        switch self {
        case .list, .place: return "orders"
        case .order(let id): return "orders/\(id)"
        }
    }
    var method: HTTPMethod {
        switch self {
        case .list, .order: return .get
        case .place: return .post
        }
    }
}

enum AccountEndpoint: APIEndpoint {
    case get
    case registerDevice(token: String)
}

extension AccountEndpoint {
    var urlPathComponent: String {
        switch self {
        case .get: return "account"
        case .registerDevice: return "devices"
        }
    }
    var method: HTTPMethod {
        switch self {
        case .get: return .get
        case .registerDevice: return .post
        }
    }
    var body: Encodable? {
        switch self {
        case .registerDevice(let token): return DeviceBody(token: token, platform: "ios")
        default: return nil
        }
    }
}

enum AdminEndpoint: APIEndpoint {
    case allOrders
}

extension AdminEndpoint {
    var urlPathComponent: String {
        switch self { case .allOrders: return "admin/orders" }
    }
    var method: HTTPMethod {
        switch self { case .allOrders: return .get }
    }
}
