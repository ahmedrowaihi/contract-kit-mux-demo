import Foundation

public extension PlaybackIDAPI {
    /// GET /video/v1/playback-ids/{PLAYBACK_ID}
    func getAssetOrLivestreamId(
        PLAYBACKID: String
    ) async throws -> GetAssetOrLiveStreamIdResponse {
        return try await self.getAssetOrLivestreamId(PLAYBACKID: PLAYBACKID, options: RequestOptions())
    }

    /// GET /video/v1/playback-ids/{PLAYBACK_ID}
    func getAssetOrLivestreamIdWithResponse(
        PLAYBACKID: String
    ) async throws -> (GetAssetOrLiveStreamIdResponse, HTTPURLResponse) {
        return try await self.getAssetOrLivestreamIdWithResponse(PLAYBACKID: PLAYBACKID, options: RequestOptions())
    }
}
