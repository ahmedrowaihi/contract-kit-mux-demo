import Foundation

public final class URLSessionStoryboardsAPI: StoryboardsAPI {
    let client: APIClient

    public init(
        client: APIClient
    ) {
        self.client = client
    }

    /// GET /{PLAYBACK_ID}/storyboard.{EXTENSION}
    public func getImageStoryboard(
        PLAYBACKID: String,
        EXTENSION: GetImageStoryboard_Param_EXTENSION,
        TOKEN: String? = nil,
        programStartTime: Int? = nil,
        programEndTime: Int? = nil,
        assetStartTime: Float? = nil,
        assetEndTime: Float? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> Data {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("\(PLAYBACKID)").appendingPathComponent("storyboard.\(EXTENSION)"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
        components.queryItems?.append(contentsOf: URLEncoding.query("TOKEN", value: TOKEN))
        components.queryItems?.append(contentsOf: URLEncoding.query("program_start_time", value: programStartTime))
        components.queryItems?.append(contentsOf: URLEncoding.query("program_end_time", value: programEndTime))
        components.queryItems?.append(contentsOf: URLEncoding.query("asset_start_time", value: assetStartTime))
        components.queryItems?.append(contentsOf: URLEncoding.query("asset_end_time", value: assetEndTime))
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

    /// GET /{PLAYBACK_ID}/storyboard.{EXTENSION}
    public func getImageStoryboardWithResponse(
        PLAYBACKID: String,
        EXTENSION: GetImageStoryboard_Param_EXTENSION,
        TOKEN: String? = nil,
        programStartTime: Int? = nil,
        programEndTime: Int? = nil,
        assetStartTime: Float? = nil,
        assetEndTime: Float? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> (Data, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("\(PLAYBACKID)").appendingPathComponent("storyboard.\(EXTENSION)"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
        components.queryItems?.append(contentsOf: URLEncoding.query("TOKEN", value: TOKEN))
        components.queryItems?.append(contentsOf: URLEncoding.query("program_start_time", value: programStartTime))
        components.queryItems?.append(contentsOf: URLEncoding.query("program_end_time", value: programEndTime))
        components.queryItems?.append(contentsOf: URLEncoding.query("asset_start_time", value: assetStartTime))
        components.queryItems?.append(contentsOf: URLEncoding.query("asset_end_time", value: assetEndTime))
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

    /// GET /{PLAYBACK_ID}/storyboard.vtt
    public func getVttStoryboard(
        PLAYBACKID: String,
        TOKEN: String? = nil,
        programStartTime: Int? = nil,
        programEndTime: Int? = nil,
        assetStartTime: Float? = nil,
        assetEndTime: Float? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> String {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("\(PLAYBACKID)").appendingPathComponent("storyboard.vtt"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
        components.queryItems?.append(contentsOf: URLEncoding.query("TOKEN", value: TOKEN))
        components.queryItems?.append(contentsOf: URLEncoding.query("program_start_time", value: programStartTime))
        components.queryItems?.append(contentsOf: URLEncoding.query("program_end_time", value: programEndTime))
        components.queryItems?.append(contentsOf: URLEncoding.query("asset_start_time", value: assetStartTime))
        components.queryItems?.append(contentsOf: URLEncoding.query("asset_end_time", value: assetEndTime))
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

    /// GET /{PLAYBACK_ID}/storyboard.vtt
    public func getVttStoryboardWithResponse(
        PLAYBACKID: String,
        TOKEN: String? = nil,
        programStartTime: Int? = nil,
        programEndTime: Int? = nil,
        assetStartTime: Float? = nil,
        assetEndTime: Float? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> (String, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("\(PLAYBACKID)").appendingPathComponent("storyboard.vtt"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
        components.queryItems?.append(contentsOf: URLEncoding.query("TOKEN", value: TOKEN))
        components.queryItems?.append(contentsOf: URLEncoding.query("program_start_time", value: programStartTime))
        components.queryItems?.append(contentsOf: URLEncoding.query("program_end_time", value: programEndTime))
        components.queryItems?.append(contentsOf: URLEncoding.query("asset_start_time", value: assetStartTime))
        components.queryItems?.append(contentsOf: URLEncoding.query("asset_end_time", value: assetEndTime))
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

    /// GET /{PLAYBACK_ID}/storyboard.json
    public func getJsonStoryboard(
        PLAYBACKID: String,
        TOKEN: String? = nil,
        programStartTime: Int? = nil,
        programEndTime: Int? = nil,
        assetStartTime: Float? = nil,
        assetEndTime: Float? = nil,
        format: GetJsonStoryboard_Param_Format? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> String {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("\(PLAYBACKID)").appendingPathComponent("storyboard.json"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
        components.queryItems?.append(contentsOf: URLEncoding.query("TOKEN", value: TOKEN))
        components.queryItems?.append(contentsOf: URLEncoding.query("program_start_time", value: programStartTime))
        components.queryItems?.append(contentsOf: URLEncoding.query("program_end_time", value: programEndTime))
        components.queryItems?.append(contentsOf: URLEncoding.query("asset_start_time", value: assetStartTime))
        components.queryItems?.append(contentsOf: URLEncoding.query("asset_end_time", value: assetEndTime))
        components.queryItems?.append(contentsOf: URLEncoding.query("format", value: format))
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

    /// GET /{PLAYBACK_ID}/storyboard.json
    public func getJsonStoryboardWithResponse(
        PLAYBACKID: String,
        TOKEN: String? = nil,
        programStartTime: Int? = nil,
        programEndTime: Int? = nil,
        assetStartTime: Float? = nil,
        assetEndTime: Float? = nil,
        format: GetJsonStoryboard_Param_Format? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> (String, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("\(PLAYBACKID)").appendingPathComponent("storyboard.json"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
        components.queryItems?.append(contentsOf: URLEncoding.query("TOKEN", value: TOKEN))
        components.queryItems?.append(contentsOf: URLEncoding.query("program_start_time", value: programStartTime))
        components.queryItems?.append(contentsOf: URLEncoding.query("program_end_time", value: programEndTime))
        components.queryItems?.append(contentsOf: URLEncoding.query("asset_start_time", value: assetStartTime))
        components.queryItems?.append(contentsOf: URLEncoding.query("asset_end_time", value: assetEndTime))
        components.queryItems?.append(contentsOf: URLEncoding.query("format", value: format))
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
