import Foundation

public final class URLSessionStreamingAPI: StreamingAPI {
    let client: APIClient

    public init(
        client: APIClient
    ) {
        self.client = client
    }

    /// GET /{PLAYBACK_ID}.m3u8
    public func getHlsManifest(
        PLAYBACKID: String,
        TOKEN: String? = nil,
        redundantStreams: Bool? = nil,
        rokuTrickPlay: Bool? = nil,
        defaultSubtitlesLang: String? = nil,
        maxResolution: GetHlsManifest_Param_MaxResolution? = nil,
        minResolution: GetHlsManifest_Param_MinResolution? = nil,
        renditionOrder: GetHlsManifest_Param_RenditionOrder? = nil,
        programStartTime: Int? = nil,
        programEndTime: Int? = nil,
        assetStartTime: Float? = nil,
        assetEndTime: Float? = nil,
        excludePdt: Bool? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> String {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("\(PLAYBACKID).m3u8"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
        components.queryItems?.append(contentsOf: URLEncoding.query("TOKEN", value: TOKEN))
        components.queryItems?.append(contentsOf: URLEncoding.query("redundant_streams", value: redundantStreams))
        components.queryItems?.append(contentsOf: URLEncoding.query("roku_trick_play", value: rokuTrickPlay))
        components.queryItems?.append(contentsOf: URLEncoding.query("default_subtitles_lang", value: defaultSubtitlesLang))
        components.queryItems?.append(contentsOf: URLEncoding.query("max_resolution", value: maxResolution))
        components.queryItems?.append(contentsOf: URLEncoding.query("min_resolution", value: minResolution))
        components.queryItems?.append(contentsOf: URLEncoding.query("rendition_order", value: renditionOrder))
        components.queryItems?.append(contentsOf: URLEncoding.query("program_start_time", value: programStartTime))
        components.queryItems?.append(contentsOf: URLEncoding.query("program_end_time", value: programEndTime))
        components.queryItems?.append(contentsOf: URLEncoding.query("asset_start_time", value: assetStartTime))
        components.queryItems?.append(contentsOf: URLEncoding.query("asset_end_time", value: assetEndTime))
        components.queryItems?.append(contentsOf: URLEncoding.query("exclude_pdt", value: excludePdt))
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

    /// GET /{PLAYBACK_ID}.m3u8
    public func getHlsManifestWithResponse(
        PLAYBACKID: String,
        TOKEN: String? = nil,
        redundantStreams: Bool? = nil,
        rokuTrickPlay: Bool? = nil,
        defaultSubtitlesLang: String? = nil,
        maxResolution: GetHlsManifest_Param_MaxResolution? = nil,
        minResolution: GetHlsManifest_Param_MinResolution? = nil,
        renditionOrder: GetHlsManifest_Param_RenditionOrder? = nil,
        programStartTime: Int? = nil,
        programEndTime: Int? = nil,
        assetStartTime: Float? = nil,
        assetEndTime: Float? = nil,
        excludePdt: Bool? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> (String, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("\(PLAYBACKID).m3u8"), resolvingAgainstBaseURL: false) else {
            throw APIError.transport(URLError(.badURL))
        }
        var components = urlComponents
        components.queryItems = [URLQueryItem]()
        components.queryItems?.append(contentsOf: URLEncoding.query("TOKEN", value: TOKEN))
        components.queryItems?.append(contentsOf: URLEncoding.query("redundant_streams", value: redundantStreams))
        components.queryItems?.append(contentsOf: URLEncoding.query("roku_trick_play", value: rokuTrickPlay))
        components.queryItems?.append(contentsOf: URLEncoding.query("default_subtitles_lang", value: defaultSubtitlesLang))
        components.queryItems?.append(contentsOf: URLEncoding.query("max_resolution", value: maxResolution))
        components.queryItems?.append(contentsOf: URLEncoding.query("min_resolution", value: minResolution))
        components.queryItems?.append(contentsOf: URLEncoding.query("rendition_order", value: renditionOrder))
        components.queryItems?.append(contentsOf: URLEncoding.query("program_start_time", value: programStartTime))
        components.queryItems?.append(contentsOf: URLEncoding.query("program_end_time", value: programEndTime))
        components.queryItems?.append(contentsOf: URLEncoding.query("asset_start_time", value: assetStartTime))
        components.queryItems?.append(contentsOf: URLEncoding.query("asset_end_time", value: assetEndTime))
        components.queryItems?.append(contentsOf: URLEncoding.query("exclude_pdt", value: excludePdt))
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

    /// GET /{PLAYBACK_ID}/{FILENAME}
    public func getStaticRendition(
        PLAYBACKID: String,
        FILENAME: GetStaticRendition_Param_FILENAME,
        TOKEN: String? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> Data {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("\(PLAYBACKID)").appendingPathComponent("\(FILENAME)"), resolvingAgainstBaseURL: false) else {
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
        return try await client.execute(request, as: Data.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /{PLAYBACK_ID}/{FILENAME}
    public func getStaticRenditionWithResponse(
        PLAYBACKID: String,
        FILENAME: GetStaticRendition_Param_FILENAME,
        TOKEN: String? = nil,
        options: RequestOptions = RequestOptions()
    ) async throws -> (Data, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        guard let urlComponents = URLComponents(url: baseURL.appendingPathComponent("\(PLAYBACKID)").appendingPathComponent("\(FILENAME)"), resolvingAgainstBaseURL: false) else {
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
        return try await client.executeWithResponse(request, as: Data.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }
}
