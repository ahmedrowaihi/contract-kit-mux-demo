import Foundation

public final class URLSessionJobsAPI: JobsAPI {
    let client: APIClient

    public init(
        client: APIClient
    ) {
        self.client = client
    }

    /// GET /robots/v0/jobs
    public func listJobs(
        workflow: ListJobs_Param_Workflow? = nil,
        status: Any? = nil,
        assetId: String? = nil,
        limit: Int? = nil,
        page: Int? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> ListJobsResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("robots").appendingPathComponent("v0").appendingPathComponent("jobs"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
        components.queryItems?.append(contentsOf: URLEncoding.query("workflow", value: workflow))
        components.queryItems?.append(contentsOf: URLEncoding.query("status", value: status))
        components.queryItems?.append(contentsOf: URLEncoding.query("asset_id", value: assetId))
        components.queryItems?.append(contentsOf: URLEncoding.query("limit", value: limit))
        components.queryItems?.append(contentsOf: URLEncoding.query("page", value: page))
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
        return try await client.execute(request, as: ListJobsResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /robots/v0/jobs
    public func listJobsWithResponse(
        workflow: ListJobs_Param_Workflow? = nil,
        status: Any? = nil,
        assetId: String? = nil,
        limit: Int? = nil,
        page: Int? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> (ListJobsResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("robots").appendingPathComponent("v0").appendingPathComponent("jobs"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
        components.queryItems?.append(contentsOf: URLEncoding.query("workflow", value: workflow))
        components.queryItems?.append(contentsOf: URLEncoding.query("status", value: status))
        components.queryItems?.append(contentsOf: URLEncoding.query("asset_id", value: assetId))
        components.queryItems?.append(contentsOf: URLEncoding.query("limit", value: limit))
        components.queryItems?.append(contentsOf: URLEncoding.query("page", value: page))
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
        return try await client.executeWithResponse(request, as: ListJobsResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// POST /robots/v0/jobs/{JOB_ID}/cancel
    public func cancelJob(
        JOBID: String,
        options: RequestOptions = RequestOptions()
    ) async throws -> CancelJobResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("robots").appendingPathComponent("v0").appendingPathComponent("jobs").appendingPathComponent("\(JOBID)").appendingPathComponent("cancel")
        var request = URLRequest(url: url)
        request.httpMethod = "POST"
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
        return try await client.execute(request, as: CancelJobResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// POST /robots/v0/jobs/{JOB_ID}/cancel
    public func cancelJobWithResponse(
        JOBID: String,
        options: RequestOptions = RequestOptions()
    ) async throws -> (CancelJobResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("robots").appendingPathComponent("v0").appendingPathComponent("jobs").appendingPathComponent("\(JOBID)").appendingPathComponent("cancel")
        var request = URLRequest(url: url)
        request.httpMethod = "POST"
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
        return try await client.executeWithResponse(request, as: CancelJobResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }
}
