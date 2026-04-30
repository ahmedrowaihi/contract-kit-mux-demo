import Foundation

public final class URLSessionDRMConfigurationsAPI: DRMConfigurationsAPI {
    let client: APIClient

    public init(
        client: APIClient
    ) {
        self.client = client
    }

    /// GET /video/v1/drm-configurations
    public func listDrmConfigurations(
        page: Int32? = nil,
        limit: Int32? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> ListDRMConfigurationsResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("drm-configurations"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
        components.queryItems?.append(contentsOf: URLEncoding.query("page", value: page))
        components.queryItems?.append(contentsOf: URLEncoding.query("limit", value: limit))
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
        return try await client.execute(request, as: ListDRMConfigurationsResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /video/v1/drm-configurations
    public func listDrmConfigurationsWithResponse(
        page: Int32? = nil,
        limit: Int32? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> (ListDRMConfigurationsResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("drm-configurations"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
        components.queryItems?.append(contentsOf: URLEncoding.query("page", value: page))
        components.queryItems?.append(contentsOf: URLEncoding.query("limit", value: limit))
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
        return try await client.executeWithResponse(request, as: ListDRMConfigurationsResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /video/v1/drm-configurations/{DRM_CONFIGURATION_ID}
    public func getDrmConfiguration(
        DRMCONFIGURATIONID: String,
        options: RequestOptions = RequestOptions()
    ) async throws -> DRMConfigurationResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("drm-configurations").appendingPathComponent("\(DRMCONFIGURATIONID)")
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
        return try await client.execute(request, as: DRMConfigurationResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /video/v1/drm-configurations/{DRM_CONFIGURATION_ID}
    public func getDrmConfigurationWithResponse(
        DRMCONFIGURATIONID: String,
        options: RequestOptions = RequestOptions()
    ) async throws -> (DRMConfigurationResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("drm-configurations").appendingPathComponent("\(DRMCONFIGURATIONID)")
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
        return try await client.executeWithResponse(request, as: DRMConfigurationResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }
}
