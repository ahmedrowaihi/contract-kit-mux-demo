import Foundation

public final class URLSessionGeneratePremiumCaptionsAPI: GeneratePremiumCaptionsAPI {
    let client: APIClient

    public init(
        client: APIClient
    ) {
        self.client = client
    }

    /// POST /robots/v0/jobs/generate-premium-captions
    public func createGeneratePremiumCaptionsJob(
        body: CreateGeneratePremiumCaptionsJobRequest,
        options: RequestOptions = RequestOptions()
    ) async throws -> GeneratePremiumCaptionsJobResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("robots").appendingPathComponent("v0").appendingPathComponent("jobs").appendingPathComponent("generate-premium-captions")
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
        return try await client.execute(request, as: GeneratePremiumCaptionsJobResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// POST /robots/v0/jobs/generate-premium-captions
    public func createGeneratePremiumCaptionsJobWithResponse(
        body: CreateGeneratePremiumCaptionsJobRequest,
        options: RequestOptions = RequestOptions()
    ) async throws -> (GeneratePremiumCaptionsJobResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("robots").appendingPathComponent("v0").appendingPathComponent("jobs").appendingPathComponent("generate-premium-captions")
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
        return try await client.executeWithResponse(request, as: GeneratePremiumCaptionsJobResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /robots/v0/jobs/generate-premium-captions/{JOB_ID}
    public func getGeneratePremiumCaptionsJob(
        JOBID: String,
        options: RequestOptions = RequestOptions()
    ) async throws -> GeneratePremiumCaptionsJobResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("robots").appendingPathComponent("v0").appendingPathComponent("jobs").appendingPathComponent("generate-premium-captions").appendingPathComponent("\(JOBID)")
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
        return try await client.execute(request, as: GeneratePremiumCaptionsJobResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /robots/v0/jobs/generate-premium-captions/{JOB_ID}
    public func getGeneratePremiumCaptionsJobWithResponse(
        JOBID: String,
        options: RequestOptions = RequestOptions()
    ) async throws -> (GeneratePremiumCaptionsJobResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("robots").appendingPathComponent("v0").appendingPathComponent("jobs").appendingPathComponent("generate-premium-captions").appendingPathComponent("\(JOBID)")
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
        return try await client.executeWithResponse(request, as: GeneratePremiumCaptionsJobResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }
}
