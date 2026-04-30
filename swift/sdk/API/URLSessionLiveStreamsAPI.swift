import Foundation

public final class URLSessionLiveStreamsAPI: LiveStreamsAPI {
    let client: APIClient

    public init(
        client: APIClient
    ) {
        self.client = client
    }

    /// GET /video/v1/live-streams
    public func listLiveStreams(
        limit: Int32? = nil,
        page: Int32? = nil,
        streamKey: String? = nil,
        status: LiveStreamStatus? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> ListLiveStreamsResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("live-streams"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
        components.queryItems?.append(contentsOf: URLEncoding.query("limit", value: limit))
        components.queryItems?.append(contentsOf: URLEncoding.query("page", value: page))
        components.queryItems?.append(contentsOf: URLEncoding.query("stream_key", value: streamKey))
        components.queryItems?.append(contentsOf: URLEncoding.query("status", value: status))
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
        return try await client.execute(request, as: ListLiveStreamsResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /video/v1/live-streams
    public func listLiveStreamsWithResponse(
        limit: Int32? = nil,
        page: Int32? = nil,
        streamKey: String? = nil,
        status: LiveStreamStatus? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> (ListLiveStreamsResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("live-streams"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
        components.queryItems?.append(contentsOf: URLEncoding.query("limit", value: limit))
        components.queryItems?.append(contentsOf: URLEncoding.query("page", value: page))
        components.queryItems?.append(contentsOf: URLEncoding.query("stream_key", value: streamKey))
        components.queryItems?.append(contentsOf: URLEncoding.query("status", value: status))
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
        return try await client.executeWithResponse(request, as: ListLiveStreamsResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// POST /video/v1/live-streams
    public func createLiveStream(
        body: CreateLiveStreamRequest,
        options: RequestOptions = RequestOptions()
    ) async throws -> LiveStreamResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("live-streams")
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
        return try await client.execute(request, as: LiveStreamResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// POST /video/v1/live-streams
    public func createLiveStreamWithResponse(
        body: CreateLiveStreamRequest,
        options: RequestOptions = RequestOptions()
    ) async throws -> (LiveStreamResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("live-streams")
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
        return try await client.executeWithResponse(request, as: LiveStreamResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /video/v1/live-streams/{LIVE_STREAM_ID}
    public func getLiveStream(
        LIVESTREAMID: String,
        options: RequestOptions = RequestOptions()
    ) async throws -> LiveStreamResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("live-streams").appendingPathComponent("\(LIVESTREAMID)")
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
        return try await client.execute(request, as: LiveStreamResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /video/v1/live-streams/{LIVE_STREAM_ID}
    public func getLiveStreamWithResponse(
        LIVESTREAMID: String,
        options: RequestOptions = RequestOptions()
    ) async throws -> (LiveStreamResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("live-streams").appendingPathComponent("\(LIVESTREAMID)")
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
        return try await client.executeWithResponse(request, as: LiveStreamResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// DELETE /video/v1/live-streams/{LIVE_STREAM_ID}
    public func deleteLiveStream(
        LIVESTREAMID: String,
        options: RequestOptions = RequestOptions()
    ) async throws {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("live-streams").appendingPathComponent("\(LIVESTREAMID)")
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

    /// DELETE /video/v1/live-streams/{LIVE_STREAM_ID}
    public func deleteLiveStreamWithResponse(
        LIVESTREAMID: String,
        options: RequestOptions = RequestOptions()
    ) async throws -> HTTPURLResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("live-streams").appendingPathComponent("\(LIVESTREAMID)")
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

    /// PATCH /video/v1/live-streams/{LIVE_STREAM_ID}
    public func updateLiveStream(
        LIVESTREAMID: String,
        body: UpdateLiveStreamRequest,
        options: RequestOptions = RequestOptions()
    ) async throws -> LiveStreamResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("live-streams").appendingPathComponent("\(LIVESTREAMID)")
        var request = URLRequest(url: url)
        request.httpMethod = "PATCH"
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
        return try await client.execute(request, as: LiveStreamResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// PATCH /video/v1/live-streams/{LIVE_STREAM_ID}
    public func updateLiveStreamWithResponse(
        LIVESTREAMID: String,
        body: UpdateLiveStreamRequest,
        options: RequestOptions = RequestOptions()
    ) async throws -> (LiveStreamResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("live-streams").appendingPathComponent("\(LIVESTREAMID)")
        var request = URLRequest(url: url)
        request.httpMethod = "PATCH"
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
        return try await client.executeWithResponse(request, as: LiveStreamResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// POST /video/v1/live-streams/{LIVE_STREAM_ID}/playback-ids
    public func createLiveStreamPlaybackId(
        LIVESTREAMID: String,
        body: CreatePlaybackIDRequest,
        options: RequestOptions = RequestOptions()
    ) async throws -> CreatePlaybackIDResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("live-streams").appendingPathComponent("\(LIVESTREAMID)").appendingPathComponent("playback-ids")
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
        return try await client.execute(request, as: CreatePlaybackIDResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// POST /video/v1/live-streams/{LIVE_STREAM_ID}/playback-ids
    public func createLiveStreamPlaybackIdWithResponse(
        LIVESTREAMID: String,
        body: CreatePlaybackIDRequest,
        options: RequestOptions = RequestOptions()
    ) async throws -> (CreatePlaybackIDResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("live-streams").appendingPathComponent("\(LIVESTREAMID)").appendingPathComponent("playback-ids")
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
        return try await client.executeWithResponse(request, as: CreatePlaybackIDResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /video/v1/live-streams/{LIVE_STREAM_ID}/playback-ids/{PLAYBACK_ID}
    public func getLiveStreamPlaybackId(
        LIVESTREAMID: String,
        PLAYBACKID: String,
        options: RequestOptions = RequestOptions()
    ) async throws -> GetLiveStreamPlaybackIDResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("live-streams").appendingPathComponent("\(LIVESTREAMID)").appendingPathComponent("playback-ids").appendingPathComponent("\(PLAYBACKID)")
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
        return try await client.execute(request, as: GetLiveStreamPlaybackIDResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /video/v1/live-streams/{LIVE_STREAM_ID}/playback-ids/{PLAYBACK_ID}
    public func getLiveStreamPlaybackIdWithResponse(
        LIVESTREAMID: String,
        PLAYBACKID: String,
        options: RequestOptions = RequestOptions()
    ) async throws -> (GetLiveStreamPlaybackIDResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("live-streams").appendingPathComponent("\(LIVESTREAMID)").appendingPathComponent("playback-ids").appendingPathComponent("\(PLAYBACKID)")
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
        return try await client.executeWithResponse(request, as: GetLiveStreamPlaybackIDResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// DELETE /video/v1/live-streams/{LIVE_STREAM_ID}/playback-ids/{PLAYBACK_ID}
    public func deleteLiveStreamPlaybackId(
        LIVESTREAMID: String,
        PLAYBACKID: String,
        options: RequestOptions = RequestOptions()
    ) async throws {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("live-streams").appendingPathComponent("\(LIVESTREAMID)").appendingPathComponent("playback-ids").appendingPathComponent("\(PLAYBACKID)")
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

    /// DELETE /video/v1/live-streams/{LIVE_STREAM_ID}/playback-ids/{PLAYBACK_ID}
    public func deleteLiveStreamPlaybackIdWithResponse(
        LIVESTREAMID: String,
        PLAYBACKID: String,
        options: RequestOptions = RequestOptions()
    ) async throws -> HTTPURLResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("live-streams").appendingPathComponent("\(LIVESTREAMID)").appendingPathComponent("playback-ids").appendingPathComponent("\(PLAYBACKID)")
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

    /// POST /video/v1/live-streams/{LIVE_STREAM_ID}/reset-stream-key
    public func resetStreamKey(
        LIVESTREAMID: String,
        options: RequestOptions = RequestOptions()
    ) async throws -> LiveStreamResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("live-streams").appendingPathComponent("\(LIVESTREAMID)").appendingPathComponent("reset-stream-key")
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
        return try await client.execute(request, as: LiveStreamResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// POST /video/v1/live-streams/{LIVE_STREAM_ID}/reset-stream-key
    public func resetStreamKeyWithResponse(
        LIVESTREAMID: String,
        options: RequestOptions = RequestOptions()
    ) async throws -> (LiveStreamResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("live-streams").appendingPathComponent("\(LIVESTREAMID)").appendingPathComponent("reset-stream-key")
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
        return try await client.executeWithResponse(request, as: LiveStreamResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/complete
    public func signalLiveStreamComplete(
        LIVESTREAMID: String,
        options: RequestOptions = RequestOptions()
    ) async throws -> SignalLiveStreamCompleteResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("live-streams").appendingPathComponent("\(LIVESTREAMID)").appendingPathComponent("complete")
        var request = URLRequest(url: url)
        request.httpMethod = "PUT"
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
        return try await client.execute(request, as: SignalLiveStreamCompleteResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/complete
    public func signalLiveStreamCompleteWithResponse(
        LIVESTREAMID: String,
        options: RequestOptions = RequestOptions()
    ) async throws -> (SignalLiveStreamCompleteResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("live-streams").appendingPathComponent("\(LIVESTREAMID)").appendingPathComponent("complete")
        var request = URLRequest(url: url)
        request.httpMethod = "PUT"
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
        return try await client.executeWithResponse(request, as: SignalLiveStreamCompleteResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/disable
    public func disableLiveStream(
        LIVESTREAMID: String,
        options: RequestOptions = RequestOptions()
    ) async throws -> DisableLiveStreamResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("live-streams").appendingPathComponent("\(LIVESTREAMID)").appendingPathComponent("disable")
        var request = URLRequest(url: url)
        request.httpMethod = "PUT"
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
        return try await client.execute(request, as: DisableLiveStreamResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/disable
    public func disableLiveStreamWithResponse(
        LIVESTREAMID: String,
        options: RequestOptions = RequestOptions()
    ) async throws -> (DisableLiveStreamResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("live-streams").appendingPathComponent("\(LIVESTREAMID)").appendingPathComponent("disable")
        var request = URLRequest(url: url)
        request.httpMethod = "PUT"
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
        return try await client.executeWithResponse(request, as: DisableLiveStreamResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/enable
    public func enableLiveStream(
        LIVESTREAMID: String,
        options: RequestOptions = RequestOptions()
    ) async throws -> EnableLiveStreamResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("live-streams").appendingPathComponent("\(LIVESTREAMID)").appendingPathComponent("enable")
        var request = URLRequest(url: url)
        request.httpMethod = "PUT"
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
        return try await client.execute(request, as: EnableLiveStreamResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/enable
    public func enableLiveStreamWithResponse(
        LIVESTREAMID: String,
        options: RequestOptions = RequestOptions()
    ) async throws -> (EnableLiveStreamResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("live-streams").appendingPathComponent("\(LIVESTREAMID)").appendingPathComponent("enable")
        var request = URLRequest(url: url)
        request.httpMethod = "PUT"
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
        return try await client.executeWithResponse(request, as: EnableLiveStreamResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/embedded-subtitles
    public func updateLiveStreamEmbeddedSubtitles(
        LIVESTREAMID: String,
        body: UpdateLiveStreamEmbeddedSubtitlesRequest,
        options: RequestOptions = RequestOptions()
    ) async throws -> LiveStreamResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("live-streams").appendingPathComponent("\(LIVESTREAMID)").appendingPathComponent("embedded-subtitles")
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
        return try await client.execute(request, as: LiveStreamResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/embedded-subtitles
    public func updateLiveStreamEmbeddedSubtitlesWithResponse(
        LIVESTREAMID: String,
        body: UpdateLiveStreamEmbeddedSubtitlesRequest,
        options: RequestOptions = RequestOptions()
    ) async throws -> (LiveStreamResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("live-streams").appendingPathComponent("\(LIVESTREAMID)").appendingPathComponent("embedded-subtitles")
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
        return try await client.executeWithResponse(request, as: LiveStreamResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/generated-subtitles
    public func updateLiveStreamGeneratedSubtitles(
        LIVESTREAMID: String,
        body: UpdateLiveStreamGeneratedSubtitlesRequest,
        options: RequestOptions = RequestOptions()
    ) async throws -> LiveStreamResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("live-streams").appendingPathComponent("\(LIVESTREAMID)").appendingPathComponent("generated-subtitles")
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
        return try await client.execute(request, as: LiveStreamResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/generated-subtitles
    public func updateLiveStreamGeneratedSubtitlesWithResponse(
        LIVESTREAMID: String,
        body: UpdateLiveStreamGeneratedSubtitlesRequest,
        options: RequestOptions = RequestOptions()
    ) async throws -> (LiveStreamResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("live-streams").appendingPathComponent("\(LIVESTREAMID)").appendingPathComponent("generated-subtitles")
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
        return try await client.executeWithResponse(request, as: LiveStreamResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// POST /video/v1/live-streams/{LIVE_STREAM_ID}/simulcast-targets
    public func createLiveStreamSimulcastTarget(
        LIVESTREAMID: String,
        body: CreateSimulcastTargetRequest,
        options: RequestOptions = RequestOptions()
    ) async throws -> SimulcastTargetResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("live-streams").appendingPathComponent("\(LIVESTREAMID)").appendingPathComponent("simulcast-targets")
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
        return try await client.execute(request, as: SimulcastTargetResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// POST /video/v1/live-streams/{LIVE_STREAM_ID}/simulcast-targets
    public func createLiveStreamSimulcastTargetWithResponse(
        LIVESTREAMID: String,
        body: CreateSimulcastTargetRequest,
        options: RequestOptions = RequestOptions()
    ) async throws -> (SimulcastTargetResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("live-streams").appendingPathComponent("\(LIVESTREAMID)").appendingPathComponent("simulcast-targets")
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
        return try await client.executeWithResponse(request, as: SimulcastTargetResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /video/v1/live-streams/{LIVE_STREAM_ID}/simulcast-targets/{SIMULCAST_TARGET_ID}
    public func getLiveStreamSimulcastTarget(
        LIVESTREAMID: String,
        SIMULCASTTARGETID: String,
        options: RequestOptions = RequestOptions()
    ) async throws -> SimulcastTargetResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("live-streams").appendingPathComponent("\(LIVESTREAMID)").appendingPathComponent("simulcast-targets").appendingPathComponent("\(SIMULCASTTARGETID)")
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
        return try await client.execute(request, as: SimulcastTargetResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /video/v1/live-streams/{LIVE_STREAM_ID}/simulcast-targets/{SIMULCAST_TARGET_ID}
    public func getLiveStreamSimulcastTargetWithResponse(
        LIVESTREAMID: String,
        SIMULCASTTARGETID: String,
        options: RequestOptions = RequestOptions()
    ) async throws -> (SimulcastTargetResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("live-streams").appendingPathComponent("\(LIVESTREAMID)").appendingPathComponent("simulcast-targets").appendingPathComponent("\(SIMULCASTTARGETID)")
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
        return try await client.executeWithResponse(request, as: SimulcastTargetResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// DELETE /video/v1/live-streams/{LIVE_STREAM_ID}/simulcast-targets/{SIMULCAST_TARGET_ID}
    public func deleteLiveStreamSimulcastTarget(
        LIVESTREAMID: String,
        SIMULCASTTARGETID: String,
        options: RequestOptions = RequestOptions()
    ) async throws {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("live-streams").appendingPathComponent("\(LIVESTREAMID)").appendingPathComponent("simulcast-targets").appendingPathComponent("\(SIMULCASTTARGETID)")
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

    /// DELETE /video/v1/live-streams/{LIVE_STREAM_ID}/simulcast-targets/{SIMULCAST_TARGET_ID}
    public func deleteLiveStreamSimulcastTargetWithResponse(
        LIVESTREAMID: String,
        SIMULCASTTARGETID: String,
        options: RequestOptions = RequestOptions()
    ) async throws -> HTTPURLResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("live-streams").appendingPathComponent("\(LIVESTREAMID)").appendingPathComponent("simulcast-targets").appendingPathComponent("\(SIMULCASTTARGETID)")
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

    /// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/new-asset-settings/static-renditions
    public func updateLiveStreamNewAssetSettingsStaticRenditions(
        LIVESTREAMID: String,
        body: UpdateLiveStreamNewAssetSettingsStaticRenditionsRequest,
        options: RequestOptions = RequestOptions()
    ) async throws -> LiveStreamResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("live-streams").appendingPathComponent("\(LIVESTREAMID)").appendingPathComponent("new-asset-settings").appendingPathComponent("static-renditions")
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
        return try await client.execute(request, as: LiveStreamResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/new-asset-settings/static-renditions
    public func updateLiveStreamNewAssetSettingsStaticRenditionsWithResponse(
        LIVESTREAMID: String,
        body: UpdateLiveStreamNewAssetSettingsStaticRenditionsRequest,
        options: RequestOptions = RequestOptions()
    ) async throws -> (LiveStreamResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("live-streams").appendingPathComponent("\(LIVESTREAMID)").appendingPathComponent("new-asset-settings").appendingPathComponent("static-renditions")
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
        return try await client.executeWithResponse(request, as: LiveStreamResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// DELETE /video/v1/live-streams/{LIVE_STREAM_ID}/new-asset-settings/static-renditions
    public func deleteLiveStreamNewAssetSettingsStaticRenditions(
        LIVESTREAMID: String,
        options: RequestOptions = RequestOptions()
    ) async throws {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("live-streams").appendingPathComponent("\(LIVESTREAMID)").appendingPathComponent("new-asset-settings").appendingPathComponent("static-renditions")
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

    /// DELETE /video/v1/live-streams/{LIVE_STREAM_ID}/new-asset-settings/static-renditions
    public func deleteLiveStreamNewAssetSettingsStaticRenditionsWithResponse(
        LIVESTREAMID: String,
        options: RequestOptions = RequestOptions()
    ) async throws -> HTTPURLResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("live-streams").appendingPathComponent("\(LIVESTREAMID)").appendingPathComponent("new-asset-settings").appendingPathComponent("static-renditions")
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
