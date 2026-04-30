import Foundation

public final class URLSessionPlaybackIDAPI: PlaybackIDAPI {
    let client: APIClient

    public init(
        client: APIClient
    ) {
        self.client = client
    }

    /// GET /video/v1/playback-ids/{PLAYBACK_ID}
    public func getAssetOrLivestreamId(
        PLAYBACKID: String,
        options: RequestOptions = RequestOptions()
    ) async throws -> GetAssetOrLiveStreamIdResponse {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("playback-ids").appendingPathComponent("\(PLAYBACKID)")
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
        return try await client.execute(request, as: GetAssetOrLiveStreamIdResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }

    /// GET /video/v1/playback-ids/{PLAYBACK_ID}
    public func getAssetOrLivestreamIdWithResponse(
        PLAYBACKID: String,
        options: RequestOptions = RequestOptions()
    ) async throws -> (GetAssetOrLiveStreamIdResponse, HTTPURLResponse) {
        let client = options.client ?? self.client
        let baseURL = options.baseURL ?? client.baseURL
        let url = baseURL.appendingPathComponent("video").appendingPathComponent("v1").appendingPathComponent("playback-ids").appendingPathComponent("\(PLAYBACKID)")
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
        return try await client.executeWithResponse(request, as: GetAssetOrLiveStreamIdResponse.self, extraInterceptors: options.requestInterceptors, responseValidator: options.responseValidator, responseTransformer: options.responseTransformer)
    }
}
