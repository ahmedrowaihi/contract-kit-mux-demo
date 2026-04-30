import Foundation

public protocol LiveStreamsAPI {
    /// GET /video/v1/live-streams
    func listLiveStreams(
        limit: Int32?,
        page: Int32?,
        streamKey: String?,
        status: LiveStreamStatus?,
        options: RequestOptions
    ) async throws -> ListLiveStreamsResponse

    /// GET /video/v1/live-streams
    func listLiveStreamsWithResponse(
        limit: Int32?,
        page: Int32?,
        streamKey: String?,
        status: LiveStreamStatus?,
        options: RequestOptions
    ) async throws -> (ListLiveStreamsResponse, HTTPURLResponse)

    /// POST /video/v1/live-streams
    func createLiveStream(
        body: CreateLiveStreamRequest,
        options: RequestOptions
    ) async throws -> LiveStreamResponse

    /// POST /video/v1/live-streams
    func createLiveStreamWithResponse(
        body: CreateLiveStreamRequest,
        options: RequestOptions
    ) async throws -> (LiveStreamResponse, HTTPURLResponse)

    /// GET /video/v1/live-streams/{LIVE_STREAM_ID}
    func getLiveStream(
        LIVESTREAMID: String,
        options: RequestOptions
    ) async throws -> LiveStreamResponse

    /// GET /video/v1/live-streams/{LIVE_STREAM_ID}
    func getLiveStreamWithResponse(
        LIVESTREAMID: String,
        options: RequestOptions
    ) async throws -> (LiveStreamResponse, HTTPURLResponse)

    /// DELETE /video/v1/live-streams/{LIVE_STREAM_ID}
    func deleteLiveStream(
        LIVESTREAMID: String,
        options: RequestOptions
    ) async throws

    /// DELETE /video/v1/live-streams/{LIVE_STREAM_ID}
    func deleteLiveStreamWithResponse(
        LIVESTREAMID: String,
        options: RequestOptions
    ) async throws -> HTTPURLResponse

    /// PATCH /video/v1/live-streams/{LIVE_STREAM_ID}
    func updateLiveStream(
        LIVESTREAMID: String,
        body: UpdateLiveStreamRequest,
        options: RequestOptions
    ) async throws -> LiveStreamResponse

    /// PATCH /video/v1/live-streams/{LIVE_STREAM_ID}
    func updateLiveStreamWithResponse(
        LIVESTREAMID: String,
        body: UpdateLiveStreamRequest,
        options: RequestOptions
    ) async throws -> (LiveStreamResponse, HTTPURLResponse)

    /// POST /video/v1/live-streams/{LIVE_STREAM_ID}/playback-ids
    func createLiveStreamPlaybackId(
        LIVESTREAMID: String,
        body: CreatePlaybackIDRequest,
        options: RequestOptions
    ) async throws -> CreatePlaybackIDResponse

    /// POST /video/v1/live-streams/{LIVE_STREAM_ID}/playback-ids
    func createLiveStreamPlaybackIdWithResponse(
        LIVESTREAMID: String,
        body: CreatePlaybackIDRequest,
        options: RequestOptions
    ) async throws -> (CreatePlaybackIDResponse, HTTPURLResponse)

    /// GET /video/v1/live-streams/{LIVE_STREAM_ID}/playback-ids/{PLAYBACK_ID}
    func getLiveStreamPlaybackId(
        LIVESTREAMID: String,
        PLAYBACKID: String,
        options: RequestOptions
    ) async throws -> GetLiveStreamPlaybackIDResponse

    /// GET /video/v1/live-streams/{LIVE_STREAM_ID}/playback-ids/{PLAYBACK_ID}
    func getLiveStreamPlaybackIdWithResponse(
        LIVESTREAMID: String,
        PLAYBACKID: String,
        options: RequestOptions
    ) async throws -> (GetLiveStreamPlaybackIDResponse, HTTPURLResponse)

    /// DELETE /video/v1/live-streams/{LIVE_STREAM_ID}/playback-ids/{PLAYBACK_ID}
    func deleteLiveStreamPlaybackId(
        LIVESTREAMID: String,
        PLAYBACKID: String,
        options: RequestOptions
    ) async throws

    /// DELETE /video/v1/live-streams/{LIVE_STREAM_ID}/playback-ids/{PLAYBACK_ID}
    func deleteLiveStreamPlaybackIdWithResponse(
        LIVESTREAMID: String,
        PLAYBACKID: String,
        options: RequestOptions
    ) async throws -> HTTPURLResponse

    /// POST /video/v1/live-streams/{LIVE_STREAM_ID}/reset-stream-key
    func resetStreamKey(
        LIVESTREAMID: String,
        options: RequestOptions
    ) async throws -> LiveStreamResponse

    /// POST /video/v1/live-streams/{LIVE_STREAM_ID}/reset-stream-key
    func resetStreamKeyWithResponse(
        LIVESTREAMID: String,
        options: RequestOptions
    ) async throws -> (LiveStreamResponse, HTTPURLResponse)

    /// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/complete
    func signalLiveStreamComplete(
        LIVESTREAMID: String,
        options: RequestOptions
    ) async throws -> SignalLiveStreamCompleteResponse

    /// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/complete
    func signalLiveStreamCompleteWithResponse(
        LIVESTREAMID: String,
        options: RequestOptions
    ) async throws -> (SignalLiveStreamCompleteResponse, HTTPURLResponse)

    /// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/disable
    func disableLiveStream(
        LIVESTREAMID: String,
        options: RequestOptions
    ) async throws -> DisableLiveStreamResponse

    /// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/disable
    func disableLiveStreamWithResponse(
        LIVESTREAMID: String,
        options: RequestOptions
    ) async throws -> (DisableLiveStreamResponse, HTTPURLResponse)

    /// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/enable
    func enableLiveStream(
        LIVESTREAMID: String,
        options: RequestOptions
    ) async throws -> EnableLiveStreamResponse

    /// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/enable
    func enableLiveStreamWithResponse(
        LIVESTREAMID: String,
        options: RequestOptions
    ) async throws -> (EnableLiveStreamResponse, HTTPURLResponse)

    /// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/embedded-subtitles
    func updateLiveStreamEmbeddedSubtitles(
        LIVESTREAMID: String,
        body: UpdateLiveStreamEmbeddedSubtitlesRequest,
        options: RequestOptions
    ) async throws -> LiveStreamResponse

    /// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/embedded-subtitles
    func updateLiveStreamEmbeddedSubtitlesWithResponse(
        LIVESTREAMID: String,
        body: UpdateLiveStreamEmbeddedSubtitlesRequest,
        options: RequestOptions
    ) async throws -> (LiveStreamResponse, HTTPURLResponse)

    /// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/generated-subtitles
    func updateLiveStreamGeneratedSubtitles(
        LIVESTREAMID: String,
        body: UpdateLiveStreamGeneratedSubtitlesRequest,
        options: RequestOptions
    ) async throws -> LiveStreamResponse

    /// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/generated-subtitles
    func updateLiveStreamGeneratedSubtitlesWithResponse(
        LIVESTREAMID: String,
        body: UpdateLiveStreamGeneratedSubtitlesRequest,
        options: RequestOptions
    ) async throws -> (LiveStreamResponse, HTTPURLResponse)

    /// POST /video/v1/live-streams/{LIVE_STREAM_ID}/simulcast-targets
    func createLiveStreamSimulcastTarget(
        LIVESTREAMID: String,
        body: CreateSimulcastTargetRequest,
        options: RequestOptions
    ) async throws -> SimulcastTargetResponse

    /// POST /video/v1/live-streams/{LIVE_STREAM_ID}/simulcast-targets
    func createLiveStreamSimulcastTargetWithResponse(
        LIVESTREAMID: String,
        body: CreateSimulcastTargetRequest,
        options: RequestOptions
    ) async throws -> (SimulcastTargetResponse, HTTPURLResponse)

    /// GET /video/v1/live-streams/{LIVE_STREAM_ID}/simulcast-targets/{SIMULCAST_TARGET_ID}
    func getLiveStreamSimulcastTarget(
        LIVESTREAMID: String,
        SIMULCASTTARGETID: String,
        options: RequestOptions
    ) async throws -> SimulcastTargetResponse

    /// GET /video/v1/live-streams/{LIVE_STREAM_ID}/simulcast-targets/{SIMULCAST_TARGET_ID}
    func getLiveStreamSimulcastTargetWithResponse(
        LIVESTREAMID: String,
        SIMULCASTTARGETID: String,
        options: RequestOptions
    ) async throws -> (SimulcastTargetResponse, HTTPURLResponse)

    /// DELETE /video/v1/live-streams/{LIVE_STREAM_ID}/simulcast-targets/{SIMULCAST_TARGET_ID}
    func deleteLiveStreamSimulcastTarget(
        LIVESTREAMID: String,
        SIMULCASTTARGETID: String,
        options: RequestOptions
    ) async throws

    /// DELETE /video/v1/live-streams/{LIVE_STREAM_ID}/simulcast-targets/{SIMULCAST_TARGET_ID}
    func deleteLiveStreamSimulcastTargetWithResponse(
        LIVESTREAMID: String,
        SIMULCASTTARGETID: String,
        options: RequestOptions
    ) async throws -> HTTPURLResponse

    /// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/new-asset-settings/static-renditions
    func updateLiveStreamNewAssetSettingsStaticRenditions(
        LIVESTREAMID: String,
        body: UpdateLiveStreamNewAssetSettingsStaticRenditionsRequest,
        options: RequestOptions
    ) async throws -> LiveStreamResponse

    /// PUT /video/v1/live-streams/{LIVE_STREAM_ID}/new-asset-settings/static-renditions
    func updateLiveStreamNewAssetSettingsStaticRenditionsWithResponse(
        LIVESTREAMID: String,
        body: UpdateLiveStreamNewAssetSettingsStaticRenditionsRequest,
        options: RequestOptions
    ) async throws -> (LiveStreamResponse, HTTPURLResponse)

    /// DELETE /video/v1/live-streams/{LIVE_STREAM_ID}/new-asset-settings/static-renditions
    func deleteLiveStreamNewAssetSettingsStaticRenditions(
        LIVESTREAMID: String,
        options: RequestOptions
    ) async throws

    /// DELETE /video/v1/live-streams/{LIVE_STREAM_ID}/new-asset-settings/static-renditions
    func deleteLiveStreamNewAssetSettingsStaticRenditionsWithResponse(
        LIVESTREAMID: String,
        options: RequestOptions
    ) async throws -> HTTPURLResponse
}
