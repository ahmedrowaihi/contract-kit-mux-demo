import Foundation

public final class URLSessionAnimatedImagesAPI: AnimatedImagesAPI {
    let client: APIClient

    public init(
        client: APIClient
    ) {
        self.client = client
    }

    /// GET /{PLAYBACK_ID}/animated.{EXTENSION}
    public func getAnimated(
        PLAYBACKID: String,
        EXTENSION: GetAnimated_Param_EXTENSION,
        TOKEN: String? = nil,
        start: Float? = nil,
        end: Float? = nil,
        width: Int? = nil,
        height: Int? = nil,
        fps: Int? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> Data {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("\(PLAYBACKID)").appendingPathComponent("animated.\(EXTENSION)"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
        components.queryItems?.append(contentsOf: URLEncoding.query("TOKEN", value: TOKEN))
        components.queryItems?.append(contentsOf: URLEncoding.query("start", value: start))
        components.queryItems?.append(contentsOf: URLEncoding.query("end", value: end))
        components.queryItems?.append(contentsOf: URLEncoding.query("width", value: width))
        components.queryItems?.append(contentsOf: URLEncoding.query("height", value: height))
        components.queryItems?.append(contentsOf: URLEncoding.query("fps", value: fps))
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
        return try await client.execute(request, as: Data.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /{PLAYBACK_ID}/animated.{EXTENSION}
    public func getAnimatedWithResponse(
        PLAYBACKID: String,
        EXTENSION: GetAnimated_Param_EXTENSION,
        TOKEN: String? = nil,
        start: Float? = nil,
        end: Float? = nil,
        width: Int? = nil,
        height: Int? = nil,
        fps: Int? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> (Data, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("\(PLAYBACKID)").appendingPathComponent("animated.\(EXTENSION)"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
        components.queryItems?.append(contentsOf: URLEncoding.query("TOKEN", value: TOKEN))
        components.queryItems?.append(contentsOf: URLEncoding.query("start", value: start))
        components.queryItems?.append(contentsOf: URLEncoding.query("end", value: end))
        components.queryItems?.append(contentsOf: URLEncoding.query("width", value: width))
        components.queryItems?.append(contentsOf: URLEncoding.query("height", value: height))
        components.queryItems?.append(contentsOf: URLEncoding.query("fps", value: fps))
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
        return try await client.executeWithResponse(request, as: Data.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }
}
