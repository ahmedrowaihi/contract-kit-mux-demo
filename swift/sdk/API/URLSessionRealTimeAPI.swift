import Foundation

public final class URLSessionRealTimeAPI: RealTimeAPI {
    let client: APIClient

    public init(
        client: APIClient
    ) {
        self.client = client
    }

    /// GET /data/v1/realtime/dimensions
    public func listRealtimeDimensions(
        options: RequestOptions = RequestOptions()
    ) async throws -> ListRealTimeDimensionsResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("data").appendingPathComponent("v1").appendingPathComponent("realtime").appendingPathComponent("dimensions")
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
        return try await client.execute(request, as: ListRealTimeDimensionsResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /data/v1/realtime/dimensions
    public func listRealtimeDimensionsWithResponse(
        options: RequestOptions = RequestOptions()
    ) async throws -> (ListRealTimeDimensionsResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("data").appendingPathComponent("v1").appendingPathComponent("realtime").appendingPathComponent("dimensions")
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
        return try await client.executeWithResponse(request, as: ListRealTimeDimensionsResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /data/v1/realtime/metrics
    public func listRealtimeMetrics(
        options: RequestOptions = RequestOptions()
    ) async throws -> ListRealTimeMetricsResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("data").appendingPathComponent("v1").appendingPathComponent("realtime").appendingPathComponent("metrics")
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
        return try await client.execute(request, as: ListRealTimeMetricsResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /data/v1/realtime/metrics
    public func listRealtimeMetricsWithResponse(
        options: RequestOptions = RequestOptions()
    ) async throws -> (ListRealTimeMetricsResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("data").appendingPathComponent("v1").appendingPathComponent("realtime").appendingPathComponent("metrics")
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
        return try await client.executeWithResponse(request, as: ListRealTimeMetricsResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /data/v1/realtime/metrics/{REALTIME_METRIC_ID}/breakdown
    public func getRealtimeBreakdown(
        REALTIMEMETRICID: GetRealtimeBreakdown_Param_REALTIMEMETRICID,
        dimension: GetRealtimeBreakdown_Param_Dimension? = nil,
        timestamp: Int32? = nil,
        filters]: [String]? = nil,
        orderBy: GetRealtimeBreakdown_Param_OrderBy? = nil,
        orderDirection: GetRealtimeBreakdown_Param_OrderDirection? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> GetRealTimeBreakdownResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("data").appendingPathComponent("v1").appendingPathComponent("realtime").appendingPathComponent("metrics").appendingPathComponent("\(REALTIMEMETRICID)").appendingPathComponent("breakdown"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
        components.queryItems?.append(contentsOf: URLEncoding.query("dimension", value: dimension))
        components.queryItems?.append(contentsOf: URLEncoding.query("timestamp", value: timestamp))
        components.queryItems?.append(contentsOf: URLEncoding.query("filters[]", values: filters], style: .form, explode: true))
        components.queryItems?.append(contentsOf: URLEncoding.query("order_by", value: orderBy))
        components.queryItems?.append(contentsOf: URLEncoding.query("order_direction", value: orderDirection))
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
        return try await client.execute(request, as: GetRealTimeBreakdownResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /data/v1/realtime/metrics/{REALTIME_METRIC_ID}/breakdown
    public func getRealtimeBreakdownWithResponse(
        REALTIMEMETRICID: GetRealtimeBreakdown_Param_REALTIMEMETRICID,
        dimension: GetRealtimeBreakdown_Param_Dimension? = nil,
        timestamp: Int32? = nil,
        filters]: [String]? = nil,
        orderBy: GetRealtimeBreakdown_Param_OrderBy? = nil,
        orderDirection: GetRealtimeBreakdown_Param_OrderDirection? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> (GetRealTimeBreakdownResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("data").appendingPathComponent("v1").appendingPathComponent("realtime").appendingPathComponent("metrics").appendingPathComponent("\(REALTIMEMETRICID)").appendingPathComponent("breakdown"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
        components.queryItems?.append(contentsOf: URLEncoding.query("dimension", value: dimension))
        components.queryItems?.append(contentsOf: URLEncoding.query("timestamp", value: timestamp))
        components.queryItems?.append(contentsOf: URLEncoding.query("filters[]", values: filters], style: .form, explode: true))
        components.queryItems?.append(contentsOf: URLEncoding.query("order_by", value: orderBy))
        components.queryItems?.append(contentsOf: URLEncoding.query("order_direction", value: orderDirection))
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
        return try await client.executeWithResponse(request, as: GetRealTimeBreakdownResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /data/v1/realtime/metrics/{REALTIME_HISTOGRAM_METRIC_ID}/histogram-timeseries
    public func getRealtimeHistogramTimeseries(
        REALTIMEHISTOGRAMMETRICID: GetRealtimeHistogramTimeseries_Param_REALTIMEHISTOGRAMMETRICID,
        filters]: [String]? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> GetRealTimeHistogramTimeseriesResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("data").appendingPathComponent("v1").appendingPathComponent("realtime").appendingPathComponent("metrics").appendingPathComponent("\(REALTIMEHISTOGRAMMETRICID)").appendingPathComponent("histogram-timeseries"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
        components.queryItems?.append(contentsOf: URLEncoding.query("filters[]", values: filters], style: .form, explode: true))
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
        return try await client.execute(request, as: GetRealTimeHistogramTimeseriesResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /data/v1/realtime/metrics/{REALTIME_HISTOGRAM_METRIC_ID}/histogram-timeseries
    public func getRealtimeHistogramTimeseriesWithResponse(
        REALTIMEHISTOGRAMMETRICID: GetRealtimeHistogramTimeseries_Param_REALTIMEHISTOGRAMMETRICID,
        filters]: [String]? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> (GetRealTimeHistogramTimeseriesResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("data").appendingPathComponent("v1").appendingPathComponent("realtime").appendingPathComponent("metrics").appendingPathComponent("\(REALTIMEHISTOGRAMMETRICID)").appendingPathComponent("histogram-timeseries"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
        components.queryItems?.append(contentsOf: URLEncoding.query("filters[]", values: filters], style: .form, explode: true))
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
        return try await client.executeWithResponse(request, as: GetRealTimeHistogramTimeseriesResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /data/v1/realtime/metrics/{REALTIME_METRIC_ID}/timeseries
    public func getRealtimeTimeseries(
        REALTIMEMETRICID: GetRealtimeTimeseries_Param_REALTIMEMETRICID,
        filters]: [String]? = nil,
        timestamp: Int32? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> GetRealTimeTimeseriesResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("data").appendingPathComponent("v1").appendingPathComponent("realtime").appendingPathComponent("metrics").appendingPathComponent("\(REALTIMEMETRICID)").appendingPathComponent("timeseries"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
        components.queryItems?.append(contentsOf: URLEncoding.query("filters[]", values: filters], style: .form, explode: true))
        components.queryItems?.append(contentsOf: URLEncoding.query("timestamp", value: timestamp))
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
        return try await client.execute(request, as: GetRealTimeTimeseriesResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /data/v1/realtime/metrics/{REALTIME_METRIC_ID}/timeseries
    public func getRealtimeTimeseriesWithResponse(
        REALTIMEMETRICID: GetRealtimeTimeseries_Param_REALTIMEMETRICID,
        filters]: [String]? = nil,
        timestamp: Int32? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> (GetRealTimeTimeseriesResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("data").appendingPathComponent("v1").appendingPathComponent("realtime").appendingPathComponent("metrics").appendingPathComponent("\(REALTIMEMETRICID)").appendingPathComponent("timeseries"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
        components.queryItems?.append(contentsOf: URLEncoding.query("filters[]", values: filters], style: .form, explode: true))
        components.queryItems?.append(contentsOf: URLEncoding.query("timestamp", value: timestamp))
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
        return try await client.executeWithResponse(request, as: GetRealTimeTimeseriesResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }
}
