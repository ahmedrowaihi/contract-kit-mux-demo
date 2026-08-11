import Foundation

public final class URLSessionEditCaptionsAPI: EditCaptionsAPI {
    let client: APIClient

    public init(
        client: APIClient
    ) {
        self.client = client
    }

    /// POST /robots/v0/jobs/edit-captions
    public func createEditCaptionsJob(
        body: CreateEditCaptionsJobRequest,
        options: RequestOptions = RequestOptions()
    ) async throws -> EditCaptionsJobResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("robots").appendingPathComponent("v0").appendingPathComponent("jobs").appendingPathComponent("edit-captions")
        var request = URLRequest(url: url)
        request.httpMethod = "POST"
        if let timeout = options.timeout {
            request.timeoutInterval = timeout
        }
        request.setValue("application/json", forHTTPHeaderField: "Content-Type")
        request.httpBody = try client.encoder.encode(body)
        for schemeName in ["accessToken", "authorizationToken"] {
            if let auth = client.auth[schemeName] {
                request = auth.apply(to: request)
            }
        }
        for header in options.headers {
            request.setValue(header.value, forHTTPHeaderField: header.key)
        }
        return try await client.execute(request, as: EditCaptionsJobResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// POST /robots/v0/jobs/edit-captions
    public func createEditCaptionsJobWithResponse(
        body: CreateEditCaptionsJobRequest,
        options: RequestOptions = RequestOptions()
    ) async throws -> (EditCaptionsJobResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("robots").appendingPathComponent("v0").appendingPathComponent("jobs").appendingPathComponent("edit-captions")
        var request = URLRequest(url: url)
        request.httpMethod = "POST"
        if let timeout = options.timeout {
            request.timeoutInterval = timeout
        }
        request.setValue("application/json", forHTTPHeaderField: "Content-Type")
        request.httpBody = try client.encoder.encode(body)
        for schemeName in ["accessToken", "authorizationToken"] {
            if let auth = client.auth[schemeName] {
                request = auth.apply(to: request)
            }
        }
        for header in options.headers {
            request.setValue(header.value, forHTTPHeaderField: header.key)
        }
        return try await client.executeWithResponse(request, as: EditCaptionsJobResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /robots/v0/jobs/edit-captions/{JOB_ID}
    public func getEditCaptionsJob(
        JOBID: String,
        options: RequestOptions = RequestOptions()
    ) async throws -> EditCaptionsJobResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("robots").appendingPathComponent("v0").appendingPathComponent("jobs").appendingPathComponent("edit-captions").appendingPathComponent("\(JOBID)")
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
        return try await client.execute(request, as: EditCaptionsJobResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /robots/v0/jobs/edit-captions/{JOB_ID}
    public func getEditCaptionsJobWithResponse(
        JOBID: String,
        options: RequestOptions = RequestOptions()
    ) async throws -> (EditCaptionsJobResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("robots").appendingPathComponent("v0").appendingPathComponent("jobs").appendingPathComponent("edit-captions").appendingPathComponent("\(JOBID)")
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
        return try await client.executeWithResponse(request, as: EditCaptionsJobResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }
}
