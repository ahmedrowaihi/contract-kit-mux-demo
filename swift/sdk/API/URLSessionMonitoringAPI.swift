import Foundation

public final class URLSessionMonitoringAPI: MonitoringAPI {
    let client: APIClient

    public init(
        client: APIClient
    ) {
        self.client = client
    }

    /// GET /data/v1/monitoring/dimensions
    public func listMonitoringDimensions(
        options: RequestOptions = RequestOptions()
    ) async throws -> ListMonitoringDimensionsResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("data").appendingPathComponent("v1").appendingPathComponent("monitoring").appendingPathComponent("dimensions")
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
        return try await client.execute(request, as: ListMonitoringDimensionsResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /data/v1/monitoring/dimensions
    public func listMonitoringDimensionsWithResponse(
        options: RequestOptions = RequestOptions()
    ) async throws -> (ListMonitoringDimensionsResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("data").appendingPathComponent("v1").appendingPathComponent("monitoring").appendingPathComponent("dimensions")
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
        return try await client.executeWithResponse(request, as: ListMonitoringDimensionsResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /data/v1/monitoring/metrics
    public func listMonitoringMetrics(
        options: RequestOptions = RequestOptions()
    ) async throws -> ListMonitoringMetricsResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("data").appendingPathComponent("v1").appendingPathComponent("monitoring").appendingPathComponent("metrics")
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
        return try await client.execute(request, as: ListMonitoringMetricsResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /data/v1/monitoring/metrics
    public func listMonitoringMetricsWithResponse(
        options: RequestOptions = RequestOptions()
    ) async throws -> (ListMonitoringMetricsResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("data").appendingPathComponent("v1").appendingPathComponent("monitoring").appendingPathComponent("metrics")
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
        return try await client.executeWithResponse(request, as: ListMonitoringMetricsResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /data/v1/monitoring/metrics/{MONITORING_METRIC_ID}/breakdown
    public func getMonitoringBreakdown(
        MONITORINGMETRICID: GetMonitoringBreakdown_Param_MONITORINGMETRICID,
        dimension: GetMonitoringBreakdown_Param_Dimension? = nil,
        timestamp: Int32? = nil,
        filters]: [String]? = nil,
        orderBy: GetMonitoringBreakdown_Param_OrderBy? = nil,
        orderDirection: GetMonitoringBreakdown_Param_OrderDirection? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> GetMonitoringBreakdownResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("data").appendingPathComponent("v1").appendingPathComponent("monitoring").appendingPathComponent("metrics").appendingPathComponent("\(MONITORINGMETRICID)").appendingPathComponent("breakdown"), resolvingAgainstBaseURL: false) else {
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
        return try await client.execute(request, as: GetMonitoringBreakdownResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /data/v1/monitoring/metrics/{MONITORING_METRIC_ID}/breakdown
    public func getMonitoringBreakdownWithResponse(
        MONITORINGMETRICID: GetMonitoringBreakdown_Param_MONITORINGMETRICID,
        dimension: GetMonitoringBreakdown_Param_Dimension? = nil,
        timestamp: Int32? = nil,
        filters]: [String]? = nil,
        orderBy: GetMonitoringBreakdown_Param_OrderBy? = nil,
        orderDirection: GetMonitoringBreakdown_Param_OrderDirection? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> (GetMonitoringBreakdownResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("data").appendingPathComponent("v1").appendingPathComponent("monitoring").appendingPathComponent("metrics").appendingPathComponent("\(MONITORINGMETRICID)").appendingPathComponent("breakdown"), resolvingAgainstBaseURL: false) else {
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
        return try await client.executeWithResponse(request, as: GetMonitoringBreakdownResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /data/v1/monitoring/metrics/{MONITORING_METRIC_ID}/breakdown-timeseries
    public func getMonitoringBreakdownTimeseries(
        MONITORINGMETRICID: GetMonitoringBreakdownTimeseries_Param_MONITORINGMETRICID,
        dimension: GetMonitoringBreakdownTimeseries_Param_Dimension? = nil,
        timeframe]: [String]? = nil,
        filters]: [String]? = nil,
        limit: Int32? = nil,
        orderBy: GetMonitoringBreakdownTimeseries_Param_OrderBy? = nil,
        orderDirection: GetMonitoringBreakdownTimeseries_Param_OrderDirection? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> GetMonitoringBreakdownTimeseriesResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("data").appendingPathComponent("v1").appendingPathComponent("monitoring").appendingPathComponent("metrics").appendingPathComponent("\(MONITORINGMETRICID)").appendingPathComponent("breakdown-timeseries"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
        components.queryItems?.append(contentsOf: URLEncoding.query("dimension", value: dimension))
        components.queryItems?.append(contentsOf: URLEncoding.query("timeframe[]", values: timeframe], style: .form, explode: true))
        components.queryItems?.append(contentsOf: URLEncoding.query("filters[]", values: filters], style: .form, explode: true))
        components.queryItems?.append(contentsOf: URLEncoding.query("limit", value: limit))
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
        return try await client.execute(request, as: GetMonitoringBreakdownTimeseriesResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /data/v1/monitoring/metrics/{MONITORING_METRIC_ID}/breakdown-timeseries
    public func getMonitoringBreakdownTimeseriesWithResponse(
        MONITORINGMETRICID: GetMonitoringBreakdownTimeseries_Param_MONITORINGMETRICID,
        dimension: GetMonitoringBreakdownTimeseries_Param_Dimension? = nil,
        timeframe]: [String]? = nil,
        filters]: [String]? = nil,
        limit: Int32? = nil,
        orderBy: GetMonitoringBreakdownTimeseries_Param_OrderBy? = nil,
        orderDirection: GetMonitoringBreakdownTimeseries_Param_OrderDirection? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> (GetMonitoringBreakdownTimeseriesResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("data").appendingPathComponent("v1").appendingPathComponent("monitoring").appendingPathComponent("metrics").appendingPathComponent("\(MONITORINGMETRICID)").appendingPathComponent("breakdown-timeseries"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
        components.queryItems?.append(contentsOf: URLEncoding.query("dimension", value: dimension))
        components.queryItems?.append(contentsOf: URLEncoding.query("timeframe[]", values: timeframe], style: .form, explode: true))
        components.queryItems?.append(contentsOf: URLEncoding.query("filters[]", values: filters], style: .form, explode: true))
        components.queryItems?.append(contentsOf: URLEncoding.query("limit", value: limit))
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
        return try await client.executeWithResponse(request, as: GetMonitoringBreakdownTimeseriesResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /data/v1/monitoring/metrics/{MONITORING_HISTOGRAM_METRIC_ID}/histogram-timeseries
    public func getMonitoringHistogramTimeseries(
        MONITORINGHISTOGRAMMETRICID: GetMonitoringHistogramTimeseries_Param_MONITORINGHISTOGRAMMETRICID,
        filters]: [String]? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> GetMonitoringHistogramTimeseriesResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("data").appendingPathComponent("v1").appendingPathComponent("monitoring").appendingPathComponent("metrics").appendingPathComponent("\(MONITORINGHISTOGRAMMETRICID)").appendingPathComponent("histogram-timeseries"), resolvingAgainstBaseURL: false) else {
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
        return try await client.execute(request, as: GetMonitoringHistogramTimeseriesResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /data/v1/monitoring/metrics/{MONITORING_HISTOGRAM_METRIC_ID}/histogram-timeseries
    public func getMonitoringHistogramTimeseriesWithResponse(
        MONITORINGHISTOGRAMMETRICID: GetMonitoringHistogramTimeseries_Param_MONITORINGHISTOGRAMMETRICID,
        filters]: [String]? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> (GetMonitoringHistogramTimeseriesResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("data").appendingPathComponent("v1").appendingPathComponent("monitoring").appendingPathComponent("metrics").appendingPathComponent("\(MONITORINGHISTOGRAMMETRICID)").appendingPathComponent("histogram-timeseries"), resolvingAgainstBaseURL: false) else {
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
        return try await client.executeWithResponse(request, as: GetMonitoringHistogramTimeseriesResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /data/v1/monitoring/metrics/{MONITORING_METRIC_ID}/timeseries
    public func getMonitoringTimeseries(
        MONITORINGMETRICID: GetMonitoringTimeseries_Param_MONITORINGMETRICID,
        filters]: [String]? = nil,
        timestamp: Int32? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> GetMonitoringTimeseriesResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("data").appendingPathComponent("v1").appendingPathComponent("monitoring").appendingPathComponent("metrics").appendingPathComponent("\(MONITORINGMETRICID)").appendingPathComponent("timeseries"), resolvingAgainstBaseURL: false) else {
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
        return try await client.execute(request, as: GetMonitoringTimeseriesResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /data/v1/monitoring/metrics/{MONITORING_METRIC_ID}/timeseries
    public func getMonitoringTimeseriesWithResponse(
        MONITORINGMETRICID: GetMonitoringTimeseries_Param_MONITORINGMETRICID,
        filters]: [String]? = nil,
        timestamp: Int32? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> (GetMonitoringTimeseriesResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("data").appendingPathComponent("v1").appendingPathComponent("monitoring").appendingPathComponent("metrics").appendingPathComponent("\(MONITORINGMETRICID)").appendingPathComponent("timeseries"), resolvingAgainstBaseURL: false) else {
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
        return try await client.executeWithResponse(request, as: GetMonitoringTimeseriesResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }
}
