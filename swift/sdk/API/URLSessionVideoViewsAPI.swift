import Foundation

public final class URLSessionVideoViewsAPI: VideoViewsAPI {
    let client: APIClient

    public init(
        client: APIClient
    ) {
        self.client = client
    }

    /// GET /data/v1/video-views
    public func listVideoViews(
        limit: Int32? = nil,
        page: Int32? = nil,
        viewerId: String? = nil,
        errorId: Int32? = nil,
        orderDirection: ListVideoViews_Param_OrderDirection? = nil,
        filters]: [String]? = nil,
        metricFilters]: [String]? = nil,
        timeframe]: [String]? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> ListVideoViewsResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("data").appendingPathComponent("v1").appendingPathComponent("video-views"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
        components.queryItems?.append(contentsOf: URLEncoding.query("limit", value: limit))
        components.queryItems?.append(contentsOf: URLEncoding.query("page", value: page))
        components.queryItems?.append(contentsOf: URLEncoding.query("viewer_id", value: viewerId))
        components.queryItems?.append(contentsOf: URLEncoding.query("error_id", value: errorId))
        components.queryItems?.append(contentsOf: URLEncoding.query("order_direction", value: orderDirection))
        components.queryItems?.append(contentsOf: URLEncoding.query("filters[]", values: filters], style: .form, explode: true))
        components.queryItems?.append(contentsOf: URLEncoding.query("metric_filters[]", values: metricFilters], style: .form, explode: true))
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
        return try await client.execute(request, as: ListVideoViewsResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /data/v1/video-views
    public func listVideoViewsWithResponse(
        limit: Int32? = nil,
        page: Int32? = nil,
        viewerId: String? = nil,
        errorId: Int32? = nil,
        orderDirection: ListVideoViews_Param_OrderDirection? = nil,
        filters]: [String]? = nil,
        metricFilters]: [String]? = nil,
        timeframe]: [String]? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> (ListVideoViewsResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("data").appendingPathComponent("v1").appendingPathComponent("video-views"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
        components.queryItems?.append(contentsOf: URLEncoding.query("limit", value: limit))
        components.queryItems?.append(contentsOf: URLEncoding.query("page", value: page))
        components.queryItems?.append(contentsOf: URLEncoding.query("viewer_id", value: viewerId))
        components.queryItems?.append(contentsOf: URLEncoding.query("error_id", value: errorId))
        components.queryItems?.append(contentsOf: URLEncoding.query("order_direction", value: orderDirection))
        components.queryItems?.append(contentsOf: URLEncoding.query("filters[]", values: filters], style: .form, explode: true))
        components.queryItems?.append(contentsOf: URLEncoding.query("metric_filters[]", values: metricFilters], style: .form, explode: true))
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
        return try await client.executeWithResponse(request, as: ListVideoViewsResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /data/v1/video-views/{VIDEO_VIEW_ID}
    public func getVideoView(
        VIDEOVIEWID: String,
        options: RequestOptions = RequestOptions()
    ) async throws -> VideoViewResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("data").appendingPathComponent("v1").appendingPathComponent("video-views").appendingPathComponent("\(VIDEOVIEWID)")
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
        return try await client.execute(request, as: VideoViewResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /data/v1/video-views/{VIDEO_VIEW_ID}
    public func getVideoViewWithResponse(
        VIDEOVIEWID: String,
        options: RequestOptions = RequestOptions()
    ) async throws -> (VideoViewResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("data").appendingPathComponent("v1").appendingPathComponent("video-views").appendingPathComponent("\(VIDEOVIEWID)")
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
        return try await client.executeWithResponse(request, as: VideoViewResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }
}
