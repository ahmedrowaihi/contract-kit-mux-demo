import Foundation

public final class URLSessionIncidentsAPI: IncidentsAPI {
    let client: APIClient

    public init(
        client: APIClient
    ) {
        self.client = client
    }

    /// GET /data/v1/incidents
    public func listIncidents(
        limit: Int32? = nil,
        page: Int32? = nil,
        orderBy: ListIncidents_Param_OrderBy? = nil,
        orderDirection: ListIncidents_Param_OrderDirection? = nil,
        status: ListIncidents_Param_Status? = nil,
        severity: ListIncidents_Param_Severity? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> ListIncidentsResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("data").appendingPathComponent("v1").appendingPathComponent("incidents"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
        components.queryItems?.append(contentsOf: URLEncoding.query("limit", value: limit))
        components.queryItems?.append(contentsOf: URLEncoding.query("page", value: page))
        components.queryItems?.append(contentsOf: URLEncoding.query("order_by", value: orderBy))
        components.queryItems?.append(contentsOf: URLEncoding.query("order_direction", value: orderDirection))
        components.queryItems?.append(contentsOf: URLEncoding.query("status", value: status))
        components.queryItems?.append(contentsOf: URLEncoding.query("severity", value: severity))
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
        return try await client.execute(request, as: ListIncidentsResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /data/v1/incidents
    public func listIncidentsWithResponse(
        limit: Int32? = nil,
        page: Int32? = nil,
        orderBy: ListIncidents_Param_OrderBy? = nil,
        orderDirection: ListIncidents_Param_OrderDirection? = nil,
        status: ListIncidents_Param_Status? = nil,
        severity: ListIncidents_Param_Severity? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> (ListIncidentsResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("data").appendingPathComponent("v1").appendingPathComponent("incidents"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
        components.queryItems?.append(contentsOf: URLEncoding.query("limit", value: limit))
        components.queryItems?.append(contentsOf: URLEncoding.query("page", value: page))
        components.queryItems?.append(contentsOf: URLEncoding.query("order_by", value: orderBy))
        components.queryItems?.append(contentsOf: URLEncoding.query("order_direction", value: orderDirection))
        components.queryItems?.append(contentsOf: URLEncoding.query("status", value: status))
        components.queryItems?.append(contentsOf: URLEncoding.query("severity", value: severity))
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
        return try await client.executeWithResponse(request, as: ListIncidentsResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /data/v1/incidents/{INCIDENT_ID}
    public func getIncident(
        INCIDENTID: String,
        options: RequestOptions = RequestOptions()
    ) async throws -> IncidentResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("data").appendingPathComponent("v1").appendingPathComponent("incidents").appendingPathComponent("\(INCIDENTID)")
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
        return try await client.execute(request, as: IncidentResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /data/v1/incidents/{INCIDENT_ID}
    public func getIncidentWithResponse(
        INCIDENTID: String,
        options: RequestOptions = RequestOptions()
    ) async throws -> (IncidentResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("data").appendingPathComponent("v1").appendingPathComponent("incidents").appendingPathComponent("\(INCIDENTID)")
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
        return try await client.executeWithResponse(request, as: IncidentResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /data/v1/incidents/{INCIDENT_ID}/related
    public func listRelatedIncidents(
        INCIDENTID: String,
        limit: Int32? = nil,
        page: Int32? = nil,
        orderBy: ListRelatedIncidents_Param_OrderBy? = nil,
        orderDirection: ListRelatedIncidents_Param_OrderDirection? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> ListRelatedIncidentsResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("data").appendingPathComponent("v1").appendingPathComponent("incidents").appendingPathComponent("\(INCIDENTID)").appendingPathComponent("related"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
        components.queryItems?.append(contentsOf: URLEncoding.query("limit", value: limit))
        components.queryItems?.append(contentsOf: URLEncoding.query("page", value: page))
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
        return try await client.execute(request, as: ListRelatedIncidentsResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /data/v1/incidents/{INCIDENT_ID}/related
    public func listRelatedIncidentsWithResponse(
        INCIDENTID: String,
        limit: Int32? = nil,
        page: Int32? = nil,
        orderBy: ListRelatedIncidents_Param_OrderBy? = nil,
        orderDirection: ListRelatedIncidents_Param_OrderDirection? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> (ListRelatedIncidentsResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("data").appendingPathComponent("v1").appendingPathComponent("incidents").appendingPathComponent("\(INCIDENTID)").appendingPathComponent("related"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
        components.queryItems?.append(contentsOf: URLEncoding.query("limit", value: limit))
        components.queryItems?.append(contentsOf: URLEncoding.query("page", value: page))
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
        return try await client.executeWithResponse(request, as: ListRelatedIncidentsResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }
}
