import Foundation

public final class URLSessionUsageExportsAPI: UsageExportsAPI {
    let client: APIClient

    public init(
        client: APIClient
    ) {
        self.client = client
    }

    /// GET /system/v1/usage/exports
    public func listUsageExports(
        limit: Int32? = nil,
        page: Int32? = nil,
        timeframe]: [String]? = nil,
        downloadUrlTtl: Int? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> ListUsageExportsResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("system").appendingPathComponent("v1").appendingPathComponent("usage").appendingPathComponent("exports"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
        components.queryItems?.append(contentsOf: URLEncoding.query("limit", value: limit))
        components.queryItems?.append(contentsOf: URLEncoding.query("page", value: page))
        components.queryItems?.append(contentsOf: URLEncoding.query("timeframe[]", values: timeframe], style: .form, explode: true))
        components.queryItems?.append(contentsOf: URLEncoding.query("download_url_ttl", value: downloadUrlTtl))
        guard let url = components.url else {
            throw APIError.transport(URLError(.badURL))
        }
        var request = URLRequest(url: url)
        request.httpMethod = "GET"
        if let timeout = options.timeout {
            request.timeoutInterval = timeout
        }
        for schemeName in ["accessToken", "authorizationToken"] {
            if let auth = client.auth[schemeName] {
                request = auth.apply(to: request)
            }
        }
        for header in options.headers {
            request.setValue(header.value, forHTTPHeaderField: header.key)
        }
        return try await client.execute(request, as: ListUsageExportsResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /system/v1/usage/exports
    public func listUsageExportsWithResponse(
        limit: Int32? = nil,
        page: Int32? = nil,
        timeframe]: [String]? = nil,
        downloadUrlTtl: Int? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> (ListUsageExportsResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("system").appendingPathComponent("v1").appendingPathComponent("usage").appendingPathComponent("exports"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
        components.queryItems?.append(contentsOf: URLEncoding.query("limit", value: limit))
        components.queryItems?.append(contentsOf: URLEncoding.query("page", value: page))
        components.queryItems?.append(contentsOf: URLEncoding.query("timeframe[]", values: timeframe], style: .form, explode: true))
        components.queryItems?.append(contentsOf: URLEncoding.query("download_url_ttl", value: downloadUrlTtl))
        guard let url = components.url else {
            throw APIError.transport(URLError(.badURL))
        }
        var request = URLRequest(url: url)
        request.httpMethod = "GET"
        if let timeout = options.timeout {
            request.timeoutInterval = timeout
        }
        for schemeName in ["accessToken", "authorizationToken"] {
            if let auth = client.auth[schemeName] {
                request = auth.apply(to: request)
            }
        }
        for header in options.headers {
            request.setValue(header.value, forHTTPHeaderField: header.key)
        }
        return try await client.executeWithResponse(request, as: ListUsageExportsResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }
}
