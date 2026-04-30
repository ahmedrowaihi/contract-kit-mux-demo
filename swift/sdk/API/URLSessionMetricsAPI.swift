import Foundation

public final class URLSessionMetricsAPI: MetricsAPI {
    let client: APIClient

    public init(
        client: APIClient
    ) {
        self.client = client
    }

    /// GET /data/v1/metrics/{METRIC_ID}/breakdown
    public func listBreakdownValues(
        METRICID: ListBreakdownValues_Param_METRICID,
        groupBy: ListBreakdownValues_Param_GroupBy? = nil,
        measurement: ListBreakdownValues_Param_Measurement? = nil,
        filters]: [String]? = nil,
        metricFilters]: [String]? = nil,
        limit: Int32? = nil,
        page: Int32? = nil,
        orderBy: ListBreakdownValues_Param_OrderBy? = nil,
        orderDirection: ListBreakdownValues_Param_OrderDirection? = nil,
        timeframe]: [String]? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> ListBreakdownValuesResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("data").appendingPathComponent("v1").appendingPathComponent("metrics").appendingPathComponent("\(METRICID)").appendingPathComponent("breakdown"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
        components.queryItems?.append(contentsOf: URLEncoding.query("group_by", value: groupBy))
        components.queryItems?.append(contentsOf: URLEncoding.query("measurement", value: measurement))
        components.queryItems?.append(contentsOf: URLEncoding.query("filters[]", values: filters], style: .form, explode: true))
        components.queryItems?.append(contentsOf: URLEncoding.query("metric_filters[]", values: metricFilters], style: .form, explode: true))
        components.queryItems?.append(contentsOf: URLEncoding.query("limit", value: limit))
        components.queryItems?.append(contentsOf: URLEncoding.query("page", value: page))
        components.queryItems?.append(contentsOf: URLEncoding.query("order_by", value: orderBy))
        components.queryItems?.append(contentsOf: URLEncoding.query("order_direction", value: orderDirection))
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
        return try await client.execute(request, as: ListBreakdownValuesResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /data/v1/metrics/{METRIC_ID}/breakdown
    public func listBreakdownValuesWithResponse(
        METRICID: ListBreakdownValues_Param_METRICID,
        groupBy: ListBreakdownValues_Param_GroupBy? = nil,
        measurement: ListBreakdownValues_Param_Measurement? = nil,
        filters]: [String]? = nil,
        metricFilters]: [String]? = nil,
        limit: Int32? = nil,
        page: Int32? = nil,
        orderBy: ListBreakdownValues_Param_OrderBy? = nil,
        orderDirection: ListBreakdownValues_Param_OrderDirection? = nil,
        timeframe]: [String]? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> (ListBreakdownValuesResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("data").appendingPathComponent("v1").appendingPathComponent("metrics").appendingPathComponent("\(METRICID)").appendingPathComponent("breakdown"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
        components.queryItems?.append(contentsOf: URLEncoding.query("group_by", value: groupBy))
        components.queryItems?.append(contentsOf: URLEncoding.query("measurement", value: measurement))
        components.queryItems?.append(contentsOf: URLEncoding.query("filters[]", values: filters], style: .form, explode: true))
        components.queryItems?.append(contentsOf: URLEncoding.query("metric_filters[]", values: metricFilters], style: .form, explode: true))
        components.queryItems?.append(contentsOf: URLEncoding.query("limit", value: limit))
        components.queryItems?.append(contentsOf: URLEncoding.query("page", value: page))
        components.queryItems?.append(contentsOf: URLEncoding.query("order_by", value: orderBy))
        components.queryItems?.append(contentsOf: URLEncoding.query("order_direction", value: orderDirection))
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
        return try await client.executeWithResponse(request, as: ListBreakdownValuesResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /data/v1/metrics/{METRIC_ID}/overall
    public func getOverallValues(
        METRICID: GetOverallValues_Param_METRICID,
        timeframe]: [String]? = nil,
        filters]: [String]? = nil,
        metricFilters]: [String]? = nil,
        measurement: GetOverallValues_Param_Measurement? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> GetOverallValuesResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("data").appendingPathComponent("v1").appendingPathComponent("metrics").appendingPathComponent("\(METRICID)").appendingPathComponent("overall"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
        components.queryItems?.append(contentsOf: URLEncoding.query("timeframe[]", values: timeframe], style: .form, explode: true))
        components.queryItems?.append(contentsOf: URLEncoding.query("filters[]", values: filters], style: .form, explode: true))
        components.queryItems?.append(contentsOf: URLEncoding.query("metric_filters[]", values: metricFilters], style: .form, explode: true))
        components.queryItems?.append(contentsOf: URLEncoding.query("measurement", value: measurement))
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
        return try await client.execute(request, as: GetOverallValuesResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /data/v1/metrics/{METRIC_ID}/overall
    public func getOverallValuesWithResponse(
        METRICID: GetOverallValues_Param_METRICID,
        timeframe]: [String]? = nil,
        filters]: [String]? = nil,
        metricFilters]: [String]? = nil,
        measurement: GetOverallValues_Param_Measurement? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> (GetOverallValuesResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("data").appendingPathComponent("v1").appendingPathComponent("metrics").appendingPathComponent("\(METRICID)").appendingPathComponent("overall"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
        components.queryItems?.append(contentsOf: URLEncoding.query("timeframe[]", values: timeframe], style: .form, explode: true))
        components.queryItems?.append(contentsOf: URLEncoding.query("filters[]", values: filters], style: .form, explode: true))
        components.queryItems?.append(contentsOf: URLEncoding.query("metric_filters[]", values: metricFilters], style: .form, explode: true))
        components.queryItems?.append(contentsOf: URLEncoding.query("measurement", value: measurement))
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
        return try await client.executeWithResponse(request, as: GetOverallValuesResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /data/v1/metrics/{METRIC_ID}/insights
    public func listInsights(
        METRICID: ListInsights_Param_METRICID,
        measurement: ListInsights_Param_Measurement? = nil,
        orderDirection: ListInsights_Param_OrderDirection? = nil,
        timeframe]: [String]? = nil,
        filters]: [String]? = nil,
        metricFilters]: [String]? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> ListInsightsResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("data").appendingPathComponent("v1").appendingPathComponent("metrics").appendingPathComponent("\(METRICID)").appendingPathComponent("insights"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
        components.queryItems?.append(contentsOf: URLEncoding.query("measurement", value: measurement))
        components.queryItems?.append(contentsOf: URLEncoding.query("order_direction", value: orderDirection))
        components.queryItems?.append(contentsOf: URLEncoding.query("timeframe[]", values: timeframe], style: .form, explode: true))
        components.queryItems?.append(contentsOf: URLEncoding.query("filters[]", values: filters], style: .form, explode: true))
        components.queryItems?.append(contentsOf: URLEncoding.query("metric_filters[]", values: metricFilters], style: .form, explode: true))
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
        return try await client.execute(request, as: ListInsightsResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /data/v1/metrics/{METRIC_ID}/insights
    public func listInsightsWithResponse(
        METRICID: ListInsights_Param_METRICID,
        measurement: ListInsights_Param_Measurement? = nil,
        orderDirection: ListInsights_Param_OrderDirection? = nil,
        timeframe]: [String]? = nil,
        filters]: [String]? = nil,
        metricFilters]: [String]? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> (ListInsightsResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("data").appendingPathComponent("v1").appendingPathComponent("metrics").appendingPathComponent("\(METRICID)").appendingPathComponent("insights"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
        components.queryItems?.append(contentsOf: URLEncoding.query("measurement", value: measurement))
        components.queryItems?.append(contentsOf: URLEncoding.query("order_direction", value: orderDirection))
        components.queryItems?.append(contentsOf: URLEncoding.query("timeframe[]", values: timeframe], style: .form, explode: true))
        components.queryItems?.append(contentsOf: URLEncoding.query("filters[]", values: filters], style: .form, explode: true))
        components.queryItems?.append(contentsOf: URLEncoding.query("metric_filters[]", values: metricFilters], style: .form, explode: true))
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
        return try await client.executeWithResponse(request, as: ListInsightsResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /data/v1/metrics/{METRIC_ID}/timeseries
    public func getMetricTimeseriesData(
        METRICID: GetMetricTimeseriesData_Param_METRICID,
        timeframe]: [String]? = nil,
        filters]: [String]? = nil,
        metricFilters]: [String]? = nil,
        measurement: GetMetricTimeseriesData_Param_Measurement? = nil,
        orderDirection: GetMetricTimeseriesData_Param_OrderDirection? = nil,
        groupBy: GetMetricTimeseriesData_Param_GroupBy? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> GetMetricTimeseriesDataResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("data").appendingPathComponent("v1").appendingPathComponent("metrics").appendingPathComponent("\(METRICID)").appendingPathComponent("timeseries"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
        components.queryItems?.append(contentsOf: URLEncoding.query("timeframe[]", values: timeframe], style: .form, explode: true))
        components.queryItems?.append(contentsOf: URLEncoding.query("filters[]", values: filters], style: .form, explode: true))
        components.queryItems?.append(contentsOf: URLEncoding.query("metric_filters[]", values: metricFilters], style: .form, explode: true))
        components.queryItems?.append(contentsOf: URLEncoding.query("measurement", value: measurement))
        components.queryItems?.append(contentsOf: URLEncoding.query("order_direction", value: orderDirection))
        components.queryItems?.append(contentsOf: URLEncoding.query("group_by", value: groupBy))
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
        return try await client.execute(request, as: GetMetricTimeseriesDataResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /data/v1/metrics/{METRIC_ID}/timeseries
    public func getMetricTimeseriesDataWithResponse(
        METRICID: GetMetricTimeseriesData_Param_METRICID,
        timeframe]: [String]? = nil,
        filters]: [String]? = nil,
        metricFilters]: [String]? = nil,
        measurement: GetMetricTimeseriesData_Param_Measurement? = nil,
        orderDirection: GetMetricTimeseriesData_Param_OrderDirection? = nil,
        groupBy: GetMetricTimeseriesData_Param_GroupBy? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> (GetMetricTimeseriesDataResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("data").appendingPathComponent("v1").appendingPathComponent("metrics").appendingPathComponent("\(METRICID)").appendingPathComponent("timeseries"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
        components.queryItems?.append(contentsOf: URLEncoding.query("timeframe[]", values: timeframe], style: .form, explode: true))
        components.queryItems?.append(contentsOf: URLEncoding.query("filters[]", values: filters], style: .form, explode: true))
        components.queryItems?.append(contentsOf: URLEncoding.query("metric_filters[]", values: metricFilters], style: .form, explode: true))
        components.queryItems?.append(contentsOf: URLEncoding.query("measurement", value: measurement))
        components.queryItems?.append(contentsOf: URLEncoding.query("order_direction", value: orderDirection))
        components.queryItems?.append(contentsOf: URLEncoding.query("group_by", value: groupBy))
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
        return try await client.executeWithResponse(request, as: GetMetricTimeseriesDataResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /data/v1/metrics/comparison
    public func listAllMetricValues(
        timeframe]: [String]? = nil,
        filters]: [String]? = nil,
        metricFilters]: [String]? = nil,
        dimension: ListAllMetricValues_Param_Dimension? = nil,
        value: String? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> ListAllMetricValuesResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("data").appendingPathComponent("v1").appendingPathComponent("metrics").appendingPathComponent("comparison"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
        components.queryItems?.append(contentsOf: URLEncoding.query("timeframe[]", values: timeframe], style: .form, explode: true))
        components.queryItems?.append(contentsOf: URLEncoding.query("filters[]", values: filters], style: .form, explode: true))
        components.queryItems?.append(contentsOf: URLEncoding.query("metric_filters[]", values: metricFilters], style: .form, explode: true))
        components.queryItems?.append(contentsOf: URLEncoding.query("dimension", value: dimension))
        components.queryItems?.append(contentsOf: URLEncoding.query("value", value: value))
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
        return try await client.execute(request, as: ListAllMetricValuesResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /data/v1/metrics/comparison
    public func listAllMetricValuesWithResponse(
        timeframe]: [String]? = nil,
        filters]: [String]? = nil,
        metricFilters]: [String]? = nil,
        dimension: ListAllMetricValues_Param_Dimension? = nil,
        value: String? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> (ListAllMetricValuesResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("data").appendingPathComponent("v1").appendingPathComponent("metrics").appendingPathComponent("comparison"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
        components.queryItems?.append(contentsOf: URLEncoding.query("timeframe[]", values: timeframe], style: .form, explode: true))
        components.queryItems?.append(contentsOf: URLEncoding.query("filters[]", values: filters], style: .form, explode: true))
        components.queryItems?.append(contentsOf: URLEncoding.query("metric_filters[]", values: metricFilters], style: .form, explode: true))
        components.queryItems?.append(contentsOf: URLEncoding.query("dimension", value: dimension))
        components.queryItems?.append(contentsOf: URLEncoding.query("value", value: value))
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
        return try await client.executeWithResponse(request, as: ListAllMetricValuesResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }
}
