import Foundation

public final class URLSessionTranslateCaptionsAPI: TranslateCaptionsAPI {
    let client: APIClient

    public init(
        client: APIClient
    ) {
        self.client = client
    }

    /// POST /robots/v0/jobs/translate-captions
    public func createTranslateCaptionsJob(
        body: CreateTranslateCaptionsJobRequest,
        options: RequestOptions = RequestOptions()
    ) async throws -> TranslateCaptionsJobResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("robots").appendingPathComponent("v0").appendingPathComponent("jobs").appendingPathComponent("translate-captions")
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
        return try await client.execute(request, as: TranslateCaptionsJobResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// POST /robots/v0/jobs/translate-captions
    public func createTranslateCaptionsJobWithResponse(
        body: CreateTranslateCaptionsJobRequest,
        options: RequestOptions = RequestOptions()
    ) async throws -> (TranslateCaptionsJobResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("robots").appendingPathComponent("v0").appendingPathComponent("jobs").appendingPathComponent("translate-captions")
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
        return try await client.executeWithResponse(request, as: TranslateCaptionsJobResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /robots/v0/jobs/translate-captions/{JOB_ID}
    public func getTranslateCaptionsJob(
        JOBID: String,
        options: RequestOptions = RequestOptions()
    ) async throws -> TranslateCaptionsJobResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("robots").appendingPathComponent("v0").appendingPathComponent("jobs").appendingPathComponent("translate-captions").appendingPathComponent("\(JOBID)")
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
        return try await client.execute(request, as: TranslateCaptionsJobResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /robots/v0/jobs/translate-captions/{JOB_ID}
    public func getTranslateCaptionsJobWithResponse(
        JOBID: String,
        options: RequestOptions = RequestOptions()
    ) async throws -> (TranslateCaptionsJobResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("robots").appendingPathComponent("v0").appendingPathComponent("jobs").appendingPathComponent("translate-captions").appendingPathComponent("\(JOBID)")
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
        return try await client.executeWithResponse(request, as: TranslateCaptionsJobResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }
}
