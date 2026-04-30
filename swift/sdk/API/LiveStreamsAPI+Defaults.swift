import Foundation

public extension LiveStreamsAPI {
    /// GET /video/v1/live-streams
    func listLiveStreams(
        limit: Int32? = nil,
        page: Int32? = nil,
        streamKey: String? = nil,
        status: LiveStreamStatus? = nil
    ) async throws -> ListLiveStreamsResponse {
        return try await self.listLiveStreams(limit: limit, page: page, streamKey: streamKey, status: status, options: RequestOptions())
    }

    /// GET /video/v1/live-streams
    func listLiveStreamsWithResponse(
        limit: Int32? = nil,
        page: Int32? = nil,
        streamKey: String? = nil,
        status: LiveStreamStatus? = nil
    ) async throws -> (ListLiveStreamsResponse, HTTPURLResponse) {
        return try await self.listLiveStreamsWithResponse(limit: limit, page: page, streamKey: streamKey, status: status, options: RequestOptions())
    }

    /// POST /video/v1/live-streams
    func createLiveStream(
        body: CreateLiveStreamRequest
    ) async throws -> LiveStreamResponse {
        return try await self.createLiveStream(body: body, options: RequestOptions())
    }

    /// POST /video/v1/live-streams
    func createLiveStreamWithResponse(
        body: CreateLiveStreamRequest
    ) async throws -> (LiveStreamResponse, HTTPURLResponse) {
        return try await self.createLiveStreamWithResponse(body: body, options: RequestOptions())
    }

    /// GET /video/v1/live-streams/{LIVE_STREAM_ID}
    func getLiveStream(
        LIVESTREAMID: String
    ) async throws -> LiveStreamResponse {
        return try await self.getLiveStream(LIVESTREAMID: LIVESTREAMID, options: RequestOptions())
    }

    /// GET /video/v1/live-streams/{LIVE_STREAM_ID}
    func getLiveStreamWithResponse(
        LIVESTREAMID: String
    ) async throws -> (LiveStreamResponse, HTTPURLResponse) {
        return try await self.getLiveStreamWithResponse(LIVESTREAMID: LIVESTREAMID, options: RequestOptions())
    }

    /// DELETE /video/v1/live-streams/{LIVE_STREAM_ID}
    func deleteLiveStream(
        LIVESTREAMID: String
    ) async throws {
        try await self.deleteLiveStream(LIVESTREAMID: LIVESTREAMID, options: RequestOptions())
    }

    /// DELETE /video/v1/live-streams/{LIVE_STREAM_ID}
    func deleteLiveStreamWithResponse(
        LIVESTREAMID: String
    ) async throws -> HTTPURLResponse {
        return try await self.deleteLiveStreamWithResponse(LIVESTREAMID: LIVESTREAMID, options: RequestOptions())
    }

    /// PATCH /video/v1/live-streams/{LIVE_STREAM_ID}
    func updateLiveStream(
        LIVESTREAMID: String,
        body: UpdateLiveStreamRequest
    ) async throws -> LiveStreamResponse {
        return try await self.updateLiveStream(LIVESTREAMID: LIVESTREAMID, body: body, options: RequestOptions())
    }

    /// PATCH /video/v1/live-streams/{LIVE_STREAM_ID}
    func updateLiveStreamWithResponse(
        LIVESTREAMID: String,
        body: UpdateLiveStreamRequest
    ) async throws -> (LiveStreamResponse, HTTPURLResponse) {
        return try await self.updateLiveStreamWithResponse(LIVESTREAMID: LIVESTREAMID, body: body, options: RequestOptions())
    }

    /// POST /video/v1/live-streams/{LIVE_STREAM_ID}/playback-ids
    func createLiveStreamPlaybackId(
        LIVESTREAMID: String,
        body: CreatePlaybackIDRequest
    ) async throws -> CreatePlaybackIDResponse {
        return try await self.createLiveStreamPlaybackId(LIVESTREAMID: LIVESTREAMID, body: body, options: RequestOptions())
    }

    /// POST /video/v1/live-streams/{LIVE_STREAM_ID}/playback-ids
    func createLiveStreamPlaybackIdWithResponse(
        LIVESTREAMID: String,
        body: CreatePlaybackIDRequest
    ) async throws -> (CreatePlaybackIDResponse, HTTPURLResponse) {
        return try await self.createLiveStreamPlaybackIdWithResponse(LIVESTREAMID: LIVESTREAMID, body: body, options: RequestOptions())
    }

    /// GET /video/v1/live-streams/{LIVE_STREAM_ID}/playback-ids/{PLAYBACK_ID}
    func getLiveStreamPlaybackId(
        LIVESTREAMID: String,
        PLAYBACKID: String
    ) async throws -> GetLiveStreamPlaybackIDResponse {
        return try await self.getLiveStreamPlaybackId(LIVESTREAMID: LIVESTREAMID, PLAYBACKID: PLAYBACKID, options: RequestOptions())
    }

    /// GET /video/v1/live-streams/{LIVE_STREAM_ID}/playback-ids/{PLAYBACK_ID}
    func getLiveStreamPlaybackIdWithResponse(
        LIVESTREAMID: String,
        PLAYBACKID: String
    ) async throws -> (GetLiveStreamPlaybackIDResponse, HTTPURLResponse) {
        return try await self.getLiveStreamPlaybackIdWithResponse(LIVESTREAMID: LIVESTREAMID, PLAYBACKID: PLAYBACKID, options: RequestOptions())
    }

    /// DELETE /video/v1/live-streams/{LIVE_STREAM_ID}/playback-ids/{PLAYBACK_ID}
    func deleteLiveStreamPlaybackId(
        LIVESTREAMID: String,
        PLAYBACKID: String
    ) async throws {
        try await self.deleteLiveStreamPlaybackId(LIVESTREAMID: LIVESTREAMID, PLAYBACKID: PLAYBACKID, options: RequestOptions())
    }

    /// DELETE /video/v1/live-streams/{LIVE_STREAM_ID}/playback-ids/{PLAYBACK_ID}
    func deleteLiveStreamPlaybackIdWithResponse(
        LIVESTREAMID: String,
        PLAYBACKID: String
    ) async throws -> HTTPURLResponse {
        return try await self.deleteLiveStreamPlaybackIdWithResponse(LIVESTREAMID: LIVESTREAMID, PLAYBACKID: PLAYBACKID, options: RequestOptions())
    }

    /// POST /video/v1/live-streams/{LIVE_STREAM_ID}/reset-stream-key
    func resetStreamKey(
        LIVESTREAMID: String
    ) async throws -> LiveStreamResponse {
        return try await self.resetStreamKey(LIVESTREAMID: LIVESTREAMID, options: RequestOptions())
    }

    /// POST /video/v1/live-streams/{LIVE_STREAM_ID}/reset-stream-key
    func resetStreamKeyWithResponse(
        LIVESTREAMID: String
    ) async throws -> (LiveStreamResponse, HTTPURLResponse) {
        return try await self.resetStreamKeyWithResponse(LIVESTREAMID: LIVESTREAMID, options: RequestOptions())
    }

    /// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/complete
    func signalLiveStreamComplete(
        LIVESTREAMID: String
    ) async throws -> SignalLiveStreamCompleteResponse {
        return try await self.signalLiveStreamComplete(LIVESTREAMID: LIVESTREAMID, options: RequestOptions())
    }

    /// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/complete
    func signalLiveStreamCompleteWithResponse(
        LIVESTREAMID: String
    ) async throws -> (SignalLiveStreamCompleteResponse, HTTPURLResponse) {
        return try await self.signalLiveStreamCompleteWithResponse(LIVESTREAMID: LIVESTREAMID, options: RequestOptions())
    }

    /// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/disable
    func disableLiveStream(
        LIVESTREAMID: String
    ) async throws -> DisableLiveStreamResponse {
        return try await self.disableLiveStream(LIVESTREAMID: LIVESTREAMID, options: RequestOptions())
    }

    /// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/disable
    func disableLiveStreamWithResponse(
        LIVESTREAMID: String
    ) async throws -> (DisableLiveStreamResponse, HTTPURLResponse) {
        return try await self.disableLiveStreamWithResponse(LIVESTREAMID: LIVESTREAMID, options: RequestOptions())
    }

    /// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/enable
    func enableLiveStream(
        LIVESTREAMID: String
    ) async throws -> EnableLiveStreamResponse {
        return try await self.enableLiveStream(LIVESTREAMID: LIVESTREAMID, options: RequestOptions())
    }

    /// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/enable
    func enableLiveStreamWithResponse(
        LIVESTREAMID: String
    ) async throws -> (EnableLiveStreamResponse, HTTPURLResponse) {
        return try await self.enableLiveStreamWithResponse(LIVESTREAMID: LIVESTREAMID, options: RequestOptions())
    }

    /// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/embedded-subtitles
    func updateLiveStreamEmbeddedSubtitles(
        LIVESTREAMID: String,
        body: UpdateLiveStreamEmbeddedSubtitlesRequest
    ) async throws -> LiveStreamResponse {
        return try await self.updateLiveStreamEmbeddedSubtitles(LIVESTREAMID: LIVESTREAMID, body: body, options: RequestOptions())
    }

    /// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/embedded-subtitles
    func updateLiveStreamEmbeddedSubtitlesWithResponse(
        LIVESTREAMID: String,
        body: UpdateLiveStreamEmbeddedSubtitlesRequest
    ) async throws -> (LiveStreamResponse, HTTPURLResponse) {
        return try await self.updateLiveStreamEmbeddedSubtitlesWithResponse(LIVESTREAMID: LIVESTREAMID, body: body, options: RequestOptions())
    }

    /// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/generated-subtitles
    func updateLiveStreamGeneratedSubtitles(
        LIVESTREAMID: String,
        body: UpdateLiveStreamGeneratedSubtitlesRequest
    ) async throws -> LiveStreamResponse {
        return try await self.updateLiveStreamGeneratedSubtitles(LIVESTREAMID: LIVESTREAMID, body: body, options: RequestOptions())
    }

    /// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/generated-subtitles
    func updateLiveStreamGeneratedSubtitlesWithResponse(
        LIVESTREAMID: String,
        body: UpdateLiveStreamGeneratedSubtitlesRequest
    ) async throws -> (LiveStreamResponse, HTTPURLResponse) {
        return try await self.updateLiveStreamGeneratedSubtitlesWithResponse(LIVESTREAMID: LIVESTREAMID, body: body, options: RequestOptions())
    }

    /// POST /video/v1/live-streams/{LIVE_STREAM_ID}/simulcast-targets
    func createLiveStreamSimulcastTarget(
        LIVESTREAMID: String,
        body: CreateSimulcastTargetRequest
    ) async throws -> SimulcastTargetResponse {
        return try await self.createLiveStreamSimulcastTarget(LIVESTREAMID: LIVESTREAMID, body: body, options: RequestOptions())
    }

    /// POST /video/v1/live-streams/{LIVE_STREAM_ID}/simulcast-targets
    func createLiveStreamSimulcastTargetWithResponse(
        LIVESTREAMID: String,
        body: CreateSimulcastTargetRequest
    ) async throws -> (SimulcastTargetResponse, HTTPURLResponse) {
        return try await self.createLiveStreamSimulcastTargetWithResponse(LIVESTREAMID: LIVESTREAMID, body: body, options: RequestOptions())
    }

    /// GET /video/v1/live-streams/{LIVE_STREAM_ID}/simulcast-targets/{SIMULCAST_TARGET_ID}
    func getLiveStreamSimulcastTarget(
        LIVESTREAMID: String,
        SIMULCASTTARGETID: String
    ) async throws -> SimulcastTargetResponse {
        return try await self.getLiveStreamSimulcastTarget(LIVESTREAMID: LIVESTREAMID, SIMULCASTTARGETID: SIMULCASTTARGETID, options: RequestOptions())
    }

    /// GET /video/v1/live-streams/{LIVE_STREAM_ID}/simulcast-targets/{SIMULCAST_TARGET_ID}
    func getLiveStreamSimulcastTargetWithResponse(
        LIVESTREAMID: String,
        SIMULCASTTARGETID: String
    ) async throws -> (SimulcastTargetResponse, HTTPURLResponse) {
        return try await self.getLiveStreamSimulcastTargetWithResponse(LIVESTREAMID: LIVESTREAMID, SIMULCASTTARGETID: SIMULCASTTARGETID, options: RequestOptions())
    }

    /// DELETE /video/v1/live-streams/{LIVE_STREAM_ID}/simulcast-targets/{SIMULCAST_TARGET_ID}
    func deleteLiveStreamSimulcastTarget(
        LIVESTREAMID: String,
        SIMULCASTTARGETID: String
    ) async throws {
        try await self.deleteLiveStreamSimulcastTarget(LIVESTREAMID: LIVESTREAMID, SIMULCASTTARGETID: SIMULCASTTARGETID, options: RequestOptions())
    }

    /// DELETE /video/v1/live-streams/{LIVE_STREAM_ID}/simulcast-targets/{SIMULCAST_TARGET_ID}
    func deleteLiveStreamSimulcastTargetWithResponse(
        LIVESTREAMID: String,
        SIMULCASTTARGETID: String
    ) async throws -> HTTPURLResponse {
        return try await self.deleteLiveStreamSimulcastTargetWithResponse(LIVESTREAMID: LIVESTREAMID, SIMULCASTTARGETID: SIMULCASTTARGETID, options: RequestOptions())
    }

    /// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/new-asset-settings/static-renditions
    func updateLiveStreamNewAssetSettingsStaticRenditions(
        LIVESTREAMID: String,
        body: UpdateLiveStreamNewAssetSettingsStaticRenditionsRequest
    ) async throws -> LiveStreamResponse {
        return try await self.updateLiveStreamNewAssetSettingsStaticRenditions(LIVESTREAMID: LIVESTREAMID, body: body, options: RequestOptions())
    }

    /// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/new-asset-settings/static-renditions
    func updateLiveStreamNewAssetSettingsStaticRenditionsWithResponse(
        LIVESTREAMID: String,
        body: UpdateLiveStreamNewAssetSettingsStaticRenditionsRequest
    ) async throws -> (LiveStreamResponse, HTTPURLResponse) {
        return try await self.updateLiveStreamNewAssetSettingsStaticRenditionsWithResponse(LIVESTREAMID: LIVESTREAMID, body: body, options: RequestOptions())
    }

    /// DELETE /video/v1/live-streams/{LIVE_STREAM_ID}/new-asset-settings/static-renditions
    func deleteLiveStreamNewAssetSettingsStaticRenditions(
        LIVESTREAMID: String
    ) async throws {
        try await self.deleteLiveStreamNewAssetSettingsStaticRenditions(LIVESTREAMID: LIVESTREAMID, options: RequestOptions())
    }

    /// DELETE /video/v1/live-streams/{LIVE_STREAM_ID}/new-asset-settings/static-renditions
    func deleteLiveStreamNewAssetSettingsStaticRenditionsWithResponse(
        LIVESTREAMID: String
    ) async throws -> HTTPURLResponse {
        return try await self.deleteLiveStreamNewAssetSettingsStaticRenditionsWithResponse(LIVESTREAMID: LIVESTREAMID, options: RequestOptions())
    }
}
