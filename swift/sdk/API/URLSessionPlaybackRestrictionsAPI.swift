import Foundation

public final class URLSessionPlaybackRestrictionsAPI: PlaybackRestrictionsAPI {
    let client: APIClient

    public init(
        client: APIClient
    ) {
        self.client = client
    }

    /// GET /video/v1/playback-restrictions
    public func listPlaybackRestrictions(
        page: Int32? = nil,
        limit: Int32? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> ListPlaybackRestrictionsResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("playback-restrictions"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
        components.queryItems?.append(contentsOf: URLEncoding.query("page", value: page))
        components.queryItems?.append(contentsOf: URLEncoding.query("limit", value: limit))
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
        return try await client.execute(request, as: ListPlaybackRestrictionsResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /video/v1/playback-restrictions
    public func listPlaybackRestrictionsWithResponse(
        page: Int32? = nil,
        limit: Int32? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> (ListPlaybackRestrictionsResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("playback-restrictions"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
        components.queryItems?.append(contentsOf: URLEncoding.query("page", value: page))
        components.queryItems?.append(contentsOf: URLEncoding.query("limit", value: limit))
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
        return try await client.executeWithResponse(request, as: ListPlaybackRestrictionsResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// POST /video/v1/playback-restrictions
    public func createPlaybackRestriction(
        body: CreatePlaybackRestrictionRequest,
        options: RequestOptions = RequestOptions()
    ) async throws -> PlaybackRestrictionResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("playback-restrictions")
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
        return try await client.execute(request, as: PlaybackRestrictionResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// POST /video/v1/playback-restrictions
    public func createPlaybackRestrictionWithResponse(
        body: CreatePlaybackRestrictionRequest,
        options: RequestOptions = RequestOptions()
    ) async throws -> (PlaybackRestrictionResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("playback-restrictions")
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
        return try await client.executeWithResponse(request, as: PlaybackRestrictionResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID}
    public func getPlaybackRestriction(
        PLAYBACKRESTRICTIONID: String,
        options: RequestOptions = RequestOptions()
    ) async throws -> PlaybackRestrictionResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("playback-restrictions").appendingPathComponent("\(PLAYBACKRESTRICTIONID)")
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
        return try await client.execute(request, as: PlaybackRestrictionResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID}
    public func getPlaybackRestrictionWithResponse(
        PLAYBACKRESTRICTIONID: String,
        options: RequestOptions = RequestOptions()
    ) async throws -> (PlaybackRestrictionResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("playback-restrictions").appendingPathComponent("\(PLAYBACKRESTRICTIONID)")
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
        return try await client.executeWithResponse(request, as: PlaybackRestrictionResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// DELETE /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID}
    public func deletePlaybackRestriction(
        PLAYBACKRESTRICTIONID: String,
        options: RequestOptions = RequestOptions()
    ) async throws {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("playback-restrictions").appendingPathComponent("\(PLAYBACKRESTRICTIONID)")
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

    /// DELETE /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID}
    public func deletePlaybackRestrictionWithResponse(
        PLAYBACKRESTRICTIONID: String,
        options: RequestOptions = RequestOptions()
    ) async throws -> HTTPURLResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("playback-restrictions").appendingPathComponent("\(PLAYBACKRESTRICTIONID)")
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

    /// PUT /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID}/referrer
    public func updateReferrerDomainRestriction(
        PLAYBACKRESTRICTIONID: String,
        body: UpdateReferrerDomainRestrictionRequest,
        options: RequestOptions = RequestOptions()
    ) async throws -> PlaybackRestrictionResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("playback-restrictions").appendingPathComponent("\(PLAYBACKRESTRICTIONID)").appendingPathComponent("referrer")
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
        return try await client.execute(request, as: PlaybackRestrictionResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// PUT /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID}/referrer
    public func updateReferrerDomainRestrictionWithResponse(
        PLAYBACKRESTRICTIONID: String,
        body: UpdateReferrerDomainRestrictionRequest,
        options: RequestOptions = RequestOptions()
    ) async throws -> (PlaybackRestrictionResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("playback-restrictions").appendingPathComponent("\(PLAYBACKRESTRICTIONID)").appendingPathComponent("referrer")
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
        return try await client.executeWithResponse(request, as: PlaybackRestrictionResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// PUT /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID}/user_agent
    public func updateUserAgentRestriction(
        PLAYBACKRESTRICTIONID: String,
        body: UpdateUserAgentRestrictionRequest,
        options: RequestOptions = RequestOptions()
    ) async throws -> PlaybackRestrictionResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("playback-restrictions").appendingPathComponent("\(PLAYBACKRESTRICTIONID)").appendingPathComponent("user_agent")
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
        return try await client.execute(request, as: PlaybackRestrictionResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// PUT /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID}/user_agent
    public func updateUserAgentRestrictionWithResponse(
        PLAYBACKRESTRICTIONID: String,
        body: UpdateUserAgentRestrictionRequest,
        options: RequestOptions = RequestOptions()
    ) async throws -> (PlaybackRestrictionResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("playback-restrictions").appendingPathComponent("\(PLAYBACKRESTRICTIONID)").appendingPathComponent("user_agent")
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
        return try await client.executeWithResponse(request, as: PlaybackRestrictionResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }
}
