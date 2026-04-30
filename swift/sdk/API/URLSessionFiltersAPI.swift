import Foundation

public final class URLSessionFiltersAPI: FiltersAPI {
    let client: APIClient

    public init(
        client: APIClient
    ) {
        self.client = client
    }

    /// GET /data/v1/filters
    public func listFilters(
        options: RequestOptions = RequestOptions()
    ) async throws -> ListFiltersResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("data").appendingPathComponent("v1").appendingPathComponent("filters")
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
        return try await client.execute(request, as: ListFiltersResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /data/v1/filters
    public func listFiltersWithResponse(
        options: RequestOptions = RequestOptions()
    ) async throws -> (ListFiltersResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("data").appendingPathComponent("v1").appendingPathComponent("filters")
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
        return try await client.executeWithResponse(request, as: ListFiltersResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /data/v1/filters/{FILTER_ID}
    public func listFilterValues(
        FILTERID: String,
        limit: Int32? = nil,
        page: Int32? = nil,
        filters]: [String]? = nil,
        timeframe]: [String]? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> ListFilterValuesResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("data").appendingPathComponent("v1").appendingPathComponent("filters").appendingPathComponent("\(FILTERID)"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
        components.queryItems?.append(contentsOf: URLEncoding.query("limit", value: limit))
        components.queryItems?.append(contentsOf: URLEncoding.query("page", value: page))
        components.queryItems?.append(contentsOf: URLEncoding.query("filters[]", values: filters], style: .form, explode: true))
        components.queryItems?.append(contentsOf: URLEncoding.query("timeframe[]", values: timeframe], style: .form, explode: true))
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
        return try await client.execute(request, as: ListFilterValuesResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /data/v1/filters/{FILTER_ID}
    public func listFilterValuesWithResponse(
        FILTERID: String,
        limit: Int32? = nil,
        page: Int32? = nil,
        filters]: [String]? = nil,
        timeframe]: [String]? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> (ListFilterValuesResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("data").appendingPathComponent("v1").appendingPathComponent("filters").appendingPathComponent("\(FILTERID)"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
        components.queryItems?.append(contentsOf: URLEncoding.query("limit", value: limit))
        components.queryItems?.append(contentsOf: URLEncoding.query("page", value: page))
        components.queryItems?.append(contentsOf: URLEncoding.query("filters[]", values: filters], style: .form, explode: true))
        components.queryItems?.append(contentsOf: URLEncoding.query("timeframe[]", values: timeframe], style: .form, explode: true))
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
        return try await client.executeWithResponse(request, as: ListFilterValuesResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }
}
