import Foundation

public protocol PlaybackIDAPI {
    /// GET /video/v1/playback-ids/{PLAYBACK_ID}
    func getAssetOrLivestreamId(
        PLAYBACKID: String,
        options: RequestOptions
    ) async throws -> GetAssetOrLiveStreamIdResponse

    /// GET /video/v1/playback-ids/{PLAYBACK_ID}
    func getAssetOrLivestreamIdWithResponse(
        PLAYBACKID: String,
        options: RequestOptions
    ) async throws -> (GetAssetOrLiveStreamIdResponse, HTTPURLResponse)
}
