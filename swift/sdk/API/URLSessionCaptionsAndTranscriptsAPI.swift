import Foundation

public final class URLSessionCaptionsAndTranscriptsAPI: CaptionsAndTranscriptsAPI {
    let client: APIClient

    public init(
        client: APIClient
    ) {
        self.client = client
    }

    /// GET /{PLAYBACK_ID}/text/{TRACK_ID}.vtt
    public func getVttTextTrack(
        PLAYBACKID: String,
        TRACKID: String,
        TOKEN: String? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> String {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("\(PLAYBACKID)").appendingPathComponent("text").appendingPathComponent("\(TRACKID).vtt"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
        components.queryItems?.append(contentsOf: URLEncoding.query("TOKEN", value: TOKEN))
        guard let url = components.url else {
            throw APIError.transport(URLError(.badURL))
        }
        var request = URLRequest(url: url)
        request.httpMethod = "GET"
        if let timeout = options.timeout {
            request.timeoutInterval = timeout
        }
        for header in options.headers {
            request.setValue(header.value, forHTTPHeaderField: header.key)
        }
        return try await client.execute(request, as: String.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /{PLAYBACK_ID}/text/{TRACK_ID}.vtt
    public func getVttTextTrackWithResponse(
        PLAYBACKID: String,
        TRACKID: String,
        TOKEN: String? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> (String, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("\(PLAYBACKID)").appendingPathComponent("text").appendingPathComponent("\(TRACKID).vtt"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
        components.queryItems?.append(contentsOf: URLEncoding.query("TOKEN", value: TOKEN))
        guard let url = components.url else {
            throw APIError.transport(URLError(.badURL))
        }
        var request = URLRequest(url: url)
        request.httpMethod = "GET"
        if let timeout = options.timeout {
            request.timeoutInterval = timeout
        }
        for header in options.headers {
            request.setValue(header.value, forHTTPHeaderField: header.key)
        }
        return try await client.executeWithResponse(request, as: String.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /{PLAYBACK_ID}/text/{TRACK_ID}.txt
    public func getTranscript(
        PLAYBACKID: String,
        TRACKID: String,
        TOKEN: String? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> String {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("\(PLAYBACKID)").appendingPathComponent("text").appendingPathComponent("\(TRACKID).txt"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
        components.queryItems?.append(contentsOf: URLEncoding.query("TOKEN", value: TOKEN))
        guard let url = components.url else {
            throw APIError.transport(URLError(.badURL))
        }
        var request = URLRequest(url: url)
        request.httpMethod = "GET"
        if let timeout = options.timeout {
            request.timeoutInterval = timeout
        }
        for header in options.headers {
            request.setValue(header.value, forHTTPHeaderField: header.key)
        }
        return try await client.execute(request, as: String.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /{PLAYBACK_ID}/text/{TRACK_ID}.txt
    public func getTranscriptWithResponse(
        PLAYBACKID: String,
        TRACKID: String,
        TOKEN: String? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> (String, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("\(PLAYBACKID)").appendingPathComponent("text").appendingPathComponent("\(TRACKID).txt"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
        components.queryItems?.append(contentsOf: URLEncoding.query("TOKEN", value: TOKEN))
        guard let url = components.url else {
            throw APIError.transport(URLError(.badURL))
        }
        var request = URLRequest(url: url)
        request.httpMethod = "GET"
        if let timeout = options.timeout {
            request.timeoutInterval = timeout
        }
        for header in options.headers {
            request.setValue(header.value, forHTTPHeaderField: header.key)
        }
        return try await client.executeWithResponse(request, as: String.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }
}
