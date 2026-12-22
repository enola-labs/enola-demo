import Foundation

enum APIError: Error {
    case status(Int)
}

/// Sends endpoints to the Shopfront API and decodes the reply.
final class APIClient: @unchecked Sendable {
    static let shared = APIClient(baseURL: URL(string: "https://api.shopfront.example")!)

    private let baseURL: URL
    private let session: URLSession
    private let decoder: JSONDecoder = {
        let d = JSONDecoder()
        d.dateDecodingStrategy = .iso8601
        return d
    }()
    var token: String?

    init(baseURL: URL, session: URLSession = .shared) {
        self.baseURL = baseURL
        self.session = session
    }

    func send<T: Decodable>(_ endpoint: APIEndpoint, as type: T.Type = T.self) async throws -> T {
        let data = try await raw(endpoint)
        return try decoder.decode(T.self, from: data)
    }

    func send(_ endpoint: APIEndpoint) async throws {
        _ = try await raw(endpoint)
    }

    private func raw(_ endpoint: APIEndpoint) async throws -> Data {
        let url = baseURL
            .appendingPathComponent(endpoint.urlPrefixComponent)
            .appendingPathComponent(endpoint.urlPathComponent)
        var request = URLRequest(url: url)
        request.httpMethod = endpoint.method.rawValue
        request.setValue("application/json", forHTTPHeaderField: "Content-Type")
        if let token {
            request.setValue("Bearer \(token)", forHTTPHeaderField: "Authorization")
        }
        if let body = endpoint.body {
            request.httpBody = try JSONEncoder().encode(body)
        }
        let (data, response) = try await session.data(for: request)
        if let http = response as? HTTPURLResponse, !(200..<300).contains(http.statusCode) {
            throw APIError.status(http.statusCode)
        }
        return data
    }
}
