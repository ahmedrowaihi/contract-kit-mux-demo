package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

public interface LiveStreamsApi {
    /** GET /video/v1/live-streams */
    suspend fun listLiveStreams(
        limit: Int?,
        page: Int?,
        streamKey: String?,
        status: LiveStreamStatus?,
        options: RequestOptions
    ): ListLiveStreamsResponse

    /** GET /video/v1/live-streams */
    suspend fun listLiveStreamsWithResponse(
        limit: Int?,
        page: Int?,
        streamKey: String?,
        status: LiveStreamStatus?,
        options: RequestOptions
    ): Pair<ListLiveStreamsResponse, Response>

    /** POST /video/v1/live-streams */
    suspend fun createLiveStream(
        body: CreateLiveStreamRequest,
        options: RequestOptions
    ): LiveStreamResponse

    /** POST /video/v1/live-streams */
    suspend fun createLiveStreamWithResponse(
        body: CreateLiveStreamRequest,
        options: RequestOptions
    ): Pair<LiveStreamResponse, Response>

    /** GET /video/v1/live-streams/{LIVE_STREAM_ID} */
    suspend fun getLiveStream(
        LIVESTREAMID: String,
        options: RequestOptions
    ): LiveStreamResponse

    /** GET /video/v1/live-streams/{LIVE_STREAM_ID} */
    suspend fun getLiveStreamWithResponse(
        LIVESTREAMID: String,
        options: RequestOptions
    ): Pair<LiveStreamResponse, Response>

    /** DELETE /video/v1/live-streams/{LIVE_STREAM_ID} */
    suspend fun deleteLiveStream(
        LIVESTREAMID: String,
        options: RequestOptions
    )

    /** DELETE /video/v1/live-streams/{LIVE_STREAM_ID} */
    suspend fun deleteLiveStreamWithResponse(
        LIVESTREAMID: String,
        options: RequestOptions
    ): Response

    /** PATCH /video/v1/live-streams/{LIVE_STREAM_ID} */
    suspend fun updateLiveStream(
        LIVESTREAMID: String,
        body: UpdateLiveStreamRequest,
        options: RequestOptions
    ): LiveStreamResponse

    /** PATCH /video/v1/live-streams/{LIVE_STREAM_ID} */
    suspend fun updateLiveStreamWithResponse(
        LIVESTREAMID: String,
        body: UpdateLiveStreamRequest,
        options: RequestOptions
    ): Pair<LiveStreamResponse, Response>

    /** POST /video/v1/live-streams/{LIVE_STREAM_ID}/playback-ids */
    suspend fun createLiveStreamPlaybackId(
        LIVESTREAMID: String,
        body: CreatePlaybackIDRequest,
        options: RequestOptions
    ): CreatePlaybackIDResponse

    /** POST /video/v1/live-streams/{LIVE_STREAM_ID}/playback-ids */
    suspend fun createLiveStreamPlaybackIdWithResponse(
        LIVESTREAMID: String,
        body: CreatePlaybackIDRequest,
        options: RequestOptions
    ): Pair<CreatePlaybackIDResponse, Response>

    /** GET /video/v1/live-streams/{LIVE_STREAM_ID}/playback-ids/{PLAYBACK_ID} */
    suspend fun getLiveStreamPlaybackId(
        LIVESTREAMID: String,
        PLAYBACKID: String,
        options: RequestOptions
    ): GetLiveStreamPlaybackIDResponse

    /** GET /video/v1/live-streams/{LIVE_STREAM_ID}/playback-ids/{PLAYBACK_ID} */
    suspend fun getLiveStreamPlaybackIdWithResponse(
        LIVESTREAMID: String,
        PLAYBACKID: String,
        options: RequestOptions
    ): Pair<GetLiveStreamPlaybackIDResponse, Response>

    /** DELETE /video/v1/live-streams/{LIVE_STREAM_ID}/playback-ids/{PLAYBACK_ID} */
    suspend fun deleteLiveStreamPlaybackId(
        LIVESTREAMID: String,
        PLAYBACKID: String,
        options: RequestOptions
    )

    /** DELETE /video/v1/live-streams/{LIVE_STREAM_ID}/playback-ids/{PLAYBACK_ID} */
    suspend fun deleteLiveStreamPlaybackIdWithResponse(
        LIVESTREAMID: String,
        PLAYBACKID: String,
        options: RequestOptions
    ): Response

    /** POST /video/v1/live-streams/{LIVE_STREAM_ID}/reset-stream-key */
    suspend fun resetStreamKey(
        LIVESTREAMID: String,
        options: RequestOptions
    ): LiveStreamResponse

    /** POST /video/v1/live-streams/{LIVE_STREAM_ID}/reset-stream-key */
    suspend fun resetStreamKeyWithResponse(
        LIVESTREAMID: String,
        options: RequestOptions
    ): Pair<LiveStreamResponse, Response>

    /** PUT /video/v1/live-streams/{LIVE_STREAM_ID}/complete */
    suspend fun signalLiveStreamComplete(
        LIVESTREAMID: String,
        options: RequestOptions
    ): SignalLiveStreamCompleteResponse

    /** PUT /video/v1/live-streams/{LIVE_STREAM_ID}/complete */
    suspend fun signalLiveStreamCompleteWithResponse(
        LIVESTREAMID: String,
        options: RequestOptions
    ): Pair<SignalLiveStreamCompleteResponse, Response>

    /** PUT /video/v1/live-streams/{LIVE_STREAM_ID}/disable */
    suspend fun disableLiveStream(
        LIVESTREAMID: String,
        options: RequestOptions
    ): DisableLiveStreamResponse

    /** PUT /video/v1/live-streams/{LIVE_STREAM_ID}/disable */
    suspend fun disableLiveStreamWithResponse(
        LIVESTREAMID: String,
        options: RequestOptions
    ): Pair<DisableLiveStreamResponse, Response>

    /** PUT /video/v1/live-streams/{LIVE_STREAM_ID}/enable */
    suspend fun enableLiveStream(
        LIVESTREAMID: String,
        options: RequestOptions
    ): EnableLiveStreamResponse

    /** PUT /video/v1/live-streams/{LIVE_STREAM_ID}/enable */
    suspend fun enableLiveStreamWithResponse(
        LIVESTREAMID: String,
        options: RequestOptions
    ): Pair<EnableLiveStreamResponse, Response>

    /** PUT /video/v1/live-streams/{LIVE_STREAM_ID}/embedded-subtitles */
    suspend fun updateLiveStreamEmbeddedSubtitles(
        LIVESTREAMID: String,
        body: UpdateLiveStreamEmbeddedSubtitlesRequest,
        options: RequestOptions
    ): LiveStreamResponse

    /** PUT /video/v1/live-streams/{LIVE_STREAM_ID}/embedded-subtitles */
    suspend fun updateLiveStreamEmbeddedSubtitlesWithResponse(
        LIVESTREAMID: String,
        body: UpdateLiveStreamEmbeddedSubtitlesRequest,
        options: RequestOptions
    ): Pair<LiveStreamResponse, Response>

    /** PUT /video/v1/live-streams/{LIVE_STREAM_ID}/generated-subtitles */
    suspend fun updateLiveStreamGeneratedSubtitles(
        LIVESTREAMID: String,
        body: UpdateLiveStreamGeneratedSubtitlesRequest,
        options: RequestOptions
    ): LiveStreamResponse

    /** PUT /video/v1/live-streams/{LIVE_STREAM_ID}/generated-subtitles */
    suspend fun updateLiveStreamGeneratedSubtitlesWithResponse(
        LIVESTREAMID: String,
        body: UpdateLiveStreamGeneratedSubtitlesRequest,
        options: RequestOptions
    ): Pair<LiveStreamResponse, Response>

    /** POST /video/v1/live-streams/{LIVE_STREAM_ID}/simulcast-targets */
    suspend fun createLiveStreamSimulcastTarget(
        LIVESTREAMID: String,
        body: CreateSimulcastTargetRequest,
        options: RequestOptions
    ): SimulcastTargetResponse

    /** POST /video/v1/live-streams/{LIVE_STREAM_ID}/simulcast-targets */
    suspend fun createLiveStreamSimulcastTargetWithResponse(
        LIVESTREAMID: String,
        body: CreateSimulcastTargetRequest,
        options: RequestOptions
    ): Pair<SimulcastTargetResponse, Response>

    /** GET /video/v1/live-streams/{LIVE_STREAM_ID}/simulcast-targets/{SIMULCAST_TARGET_ID} */
    suspend fun getLiveStreamSimulcastTarget(
        LIVESTREAMID: String,
        SIMULCASTTARGETID: String,
        options: RequestOptions
    ): SimulcastTargetResponse

    /** GET /video/v1/live-streams/{LIVE_STREAM_ID}/simulcast-targets/{SIMULCAST_TARGET_ID} */
    suspend fun getLiveStreamSimulcastTargetWithResponse(
        LIVESTREAMID: String,
        SIMULCASTTARGETID: String,
        options: RequestOptions
    ): Pair<SimulcastTargetResponse, Response>

    /** DELETE /video/v1/live-streams/{LIVE_STREAM_ID}/simulcast-targets/{SIMULCAST_TARGET_ID} */
    suspend fun deleteLiveStreamSimulcastTarget(
        LIVESTREAMID: String,
        SIMULCASTTARGETID: String,
        options: RequestOptions
    )

    /** DELETE /video/v1/live-streams/{LIVE_STREAM_ID}/simulcast-targets/{SIMULCAST_TARGET_ID} */
    suspend fun deleteLiveStreamSimulcastTargetWithResponse(
        LIVESTREAMID: String,
        SIMULCASTTARGETID: String,
        options: RequestOptions
    ): Response

    /** PUT /video/v1/live-streams/{LIVE_STREAM_ID}/new-asset-settings/static-renditions */
    suspend fun updateLiveStreamNewAssetSettingsStaticRenditions(
        LIVESTREAMID: String,
        body: UpdateLiveStreamNewAssetSettingsStaticRenditionsRequest,
        options: RequestOptions
    ): LiveStreamResponse

    /** PUT /video/v1/live-streams/{LIVE_STREAM_ID}/new-asset-settings/static-renditions */
    suspend fun updateLiveStreamNewAssetSettingsStaticRenditionsWithResponse(
        LIVESTREAMID: String,
        body: UpdateLiveStreamNewAssetSettingsStaticRenditionsRequest,
        options: RequestOptions
    ): Pair<LiveStreamResponse, Response>

    /** DELETE /video/v1/live-streams/{LIVE_STREAM_ID}/new-asset-settings/static-renditions */
    suspend fun deleteLiveStreamNewAssetSettingsStaticRenditions(
        LIVESTREAMID: String,
        options: RequestOptions
    )

    /** DELETE /video/v1/live-streams/{LIVE_STREAM_ID}/new-asset-settings/static-renditions */
    suspend fun deleteLiveStreamNewAssetSettingsStaticRenditionsWithResponse(
        LIVESTREAMID: String,
        options: RequestOptions
    ): Response
}
