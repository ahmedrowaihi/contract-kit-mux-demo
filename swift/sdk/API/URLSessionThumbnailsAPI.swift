import Foundation

public final class URLSessionThumbnailsAPI: ThumbnailsAPI {
    let client: APIClient

    public init(
        client: APIClient
    ) {
        self.client = client
    }

    /// GET /{PLAYBACK_ID}/thumbnail.{EXTENSION}
    public func getThumbnail(
        PLAYBACKID: String,
        EXTENSION: GetThumbnail_Param_EXTENSION,
        TOKEN: String? = nil,
        time: Float? = nil,
        width: Int? = nil,
        height: Int? = nil,
        rotate: GetThumbnail_Param_Rotate? = nil,
        fitMode: GetThumbnail_Param_FitMode? = nil,
        flipV: Bool? = nil,
        flipH: Bool? = nil,
        programTime: Int? = nil,
        latest: Bool? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> Data {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("\(PLAYBACKID)").appendingPathComponent("thumbnail.\(EXTENSION)"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
        components.queryItems?.append(contentsOf: URLEncoding.query("TOKEN", value: TOKEN))
        components.queryItems?.append(contentsOf: URLEncoding.query("time", value: time))
        components.queryItems?.append(contentsOf: URLEncoding.query("width", value: width))
        components.queryItems?.append(contentsOf: URLEncoding.query("height", value: height))
        components.queryItems?.append(contentsOf: URLEncoding.query("rotate", value: rotate))
        components.queryItems?.append(contentsOf: URLEncoding.query("fit_mode", value: fitMode))
        components.queryItems?.append(contentsOf: URLEncoding.query("flip_v", value: flipV))
        components.queryItems?.append(contentsOf: URLEncoding.query("flip_h", value: flipH))
        components.queryItems?.append(contentsOf: URLEncoding.query("program_time", value: programTime))
        components.queryItems?.append(contentsOf: URLEncoding.query("latest", value: latest))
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

    /// GET /{PLAYBACK_ID}/thumbnail.{EXTENSION}
    public func getThumbnailWithResponse(
        PLAYBACKID: String,
        EXTENSION: GetThumbnail_Param_EXTENSION,
        TOKEN: String? = nil,
        time: Float? = nil,
        width: Int? = nil,
        height: Int? = nil,
        rotate: GetThumbnail_Param_Rotate? = nil,
        fitMode: GetThumbnail_Param_FitMode? = nil,
        flipV: Bool? = nil,
        flipH: Bool? = nil,
        programTime: Int? = nil,
        latest: Bool? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> (Data, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("\(PLAYBACKID)").appendingPathComponent("thumbnail.\(EXTENSION)"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
        components.queryItems?.append(contentsOf: URLEncoding.query("TOKEN", value: TOKEN))
        components.queryItems?.append(contentsOf: URLEncoding.query("time", value: time))
        components.queryItems?.append(contentsOf: URLEncoding.query("width", value: width))
        components.queryItems?.append(contentsOf: URLEncoding.query("height", value: height))
        components.queryItems?.append(contentsOf: URLEncoding.query("rotate", value: rotate))
        components.queryItems?.append(contentsOf: URLEncoding.query("fit_mode", value: fitMode))
        components.queryItems?.append(contentsOf: URLEncoding.query("flip_v", value: flipV))
        components.queryItems?.append(contentsOf: URLEncoding.query("flip_h", value: flipH))
        components.queryItems?.append(contentsOf: URLEncoding.query("program_time", value: programTime))
        components.queryItems?.append(contentsOf: URLEncoding.query("latest", value: latest))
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
