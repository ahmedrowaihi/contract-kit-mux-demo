import Foundation

public final class URLSessionTranscriptionVocabulariesAPI: TranscriptionVocabulariesAPI {
    let client: APIClient

    public init(
        client: APIClient
    ) {
        self.client = client
    }

    /// GET /video/v1/transcription-vocabularies
    public func listTranscriptionVocabularies(
        limit: Int32? = nil,
        page: Int32? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> ListTranscriptionVocabulariesResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("transcription-vocabularies"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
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
        return try await client.execute(request, as: ListTranscriptionVocabulariesResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /video/v1/transcription-vocabularies
    public func listTranscriptionVocabulariesWithResponse(
        limit: Int32? = nil,
        page: Int32? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> (ListTranscriptionVocabulariesResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("transcription-vocabularies"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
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
        return try await client.executeWithResponse(request, as: ListTranscriptionVocabulariesResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// POST /video/v1/transcription-vocabularies
    public func createTranscriptionVocabulary(
        body: CreateTranscriptionVocabularyRequest,
        options: RequestOptions = RequestOptions()
    ) async throws -> TranscriptionVocabularyResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("transcription-vocabularies")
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
        return try await client.execute(request, as: TranscriptionVocabularyResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// POST /video/v1/transcription-vocabularies
    public func createTranscriptionVocabularyWithResponse(
        body: CreateTranscriptionVocabularyRequest,
        options: RequestOptions = RequestOptions()
    ) async throws -> (TranscriptionVocabularyResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("transcription-vocabularies")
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
        return try await client.executeWithResponse(request, as: TranscriptionVocabularyResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /video/v1/transcription-vocabularies/{TRANSCRIPTION_VOCABULARY_ID}
    public func getTranscriptionVocabulary(
        TRANSCRIPTIONVOCABULARYID: String,
        options: RequestOptions = RequestOptions()
    ) async throws -> TranscriptionVocabularyResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("transcription-vocabularies").appendingPathComponent("\(TRANSCRIPTIONVOCABULARYID)")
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
        return try await client.execute(request, as: TranscriptionVocabularyResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /video/v1/transcription-vocabularies/{TRANSCRIPTION_VOCABULARY_ID}
    public func getTranscriptionVocabularyWithResponse(
        TRANSCRIPTIONVOCABULARYID: String,
        options: RequestOptions = RequestOptions()
    ) async throws -> (TranscriptionVocabularyResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("transcription-vocabularies").appendingPathComponent("\(TRANSCRIPTIONVOCABULARYID)")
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
        return try await client.executeWithResponse(request, as: TranscriptionVocabularyResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// PUT /video/v1/transcription-vocabularies/{TRANSCRIPTION_VOCABULARY_ID}
    public func updateTranscriptionVocabulary(
        TRANSCRIPTIONVOCABULARYID: String,
        body: UpdateTranscriptionVocabularyRequest,
        options: RequestOptions = RequestOptions()
    ) async throws -> TranscriptionVocabularyResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("transcription-vocabularies").appendingPathComponent("\(TRANSCRIPTIONVOCABULARYID)")
        var request = URLRequest(url: url)
        request.httpMethod = "PUT"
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
        return try await client.execute(request, as: TranscriptionVocabularyResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// PUT /video/v1/transcription-vocabularies/{TRANSCRIPTION_VOCABULARY_ID}
    public func updateTranscriptionVocabularyWithResponse(
        TRANSCRIPTIONVOCABULARYID: String,
        body: UpdateTranscriptionVocabularyRequest,
        options: RequestOptions = RequestOptions()
    ) async throws -> (TranscriptionVocabularyResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("transcription-vocabularies").appendingPathComponent("\(TRANSCRIPTIONVOCABULARYID)")
        var request = URLRequest(url: url)
        request.httpMethod = "PUT"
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
        return try await client.executeWithResponse(request, as: TranscriptionVocabularyResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// DELETE /video/v1/transcription-vocabularies/{TRANSCRIPTION_VOCABULARY_ID}
    public func deleteTranscriptionVocabulary(
        TRANSCRIPTIONVOCABULARYID: String,
        options: RequestOptions = RequestOptions()
    ) async throws {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("transcription-vocabularies").appendingPathComponent("\(TRANSCRIPTIONVOCABULARYID)")
        var request = URLRequest(url: url)
        request.httpMethod = "DELETE"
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
        try await client.execute(request, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator)
    }

    /// DELETE /video/v1/transcription-vocabularies/{TRANSCRIPTION_VOCABULARY_ID}
    public func deleteTranscriptionVocabularyWithResponse(
        TRANSCRIPTIONVOCABULARYID: String,
        options: RequestOptions = RequestOptions()
    ) async throws -> HTTPURLResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("transcription-vocabularies").appendingPathComponent("\(TRANSCRIPTIONVOCABULARYID)")
        var request = URLRequest(url: url)
        request.httpMethod = "DELETE"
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
        return try await client.executeWithResponse(request, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator)
    }
}
