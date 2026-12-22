import Foundation

/// One request the app can make. Feature enums conform and supply the path and
/// verb; the version prefix is shared by every endpoint.
protocol APIEndpoint: Sendable {
    var urlPrefixComponent: String { get }
    var urlPathComponent: String { get }
    var method: HTTPMethod { get }
    var body: Encodable? { get }
}

extension APIEndpoint {
    var urlPrefixComponent: String { "api/v1" }
    var body: Encodable? { nil }
}
