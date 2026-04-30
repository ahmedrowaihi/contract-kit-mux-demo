package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

/** GET /video/v1/live-streams */
public suspend fun LiveStreamsApi.listLiveStreams(
    limit: Int?,
    page: Int?,
    streamKey: String?,
    status: LiveStreamStatus?
): ListLiveStreamsResponse {
    return this.listLiveStreams(limit = limit, page = page, streamKey = streamKey, status = status, options = RequestOptions())
}

/** GET /video/v1/live-streams */
public suspend fun LiveStreamsApi.listLiveStreamsWithResponse(
    limit: Int?,
    page: Int?,
    streamKey: String?,
    status: LiveStreamStatus?
): Pair<ListLiveStreamsResponse, Response> {
    return this.listLiveStreamsWithResponse(limit = limit, page = page, streamKey = streamKey, status = status, options = RequestOptions())
}

/** POST /video/v1/live-streams */
public suspend fun LiveStreamsApi.createLiveStream(
    body: CreateLiveStreamRequest
): LiveStreamResponse {
    return this.createLiveStream(body = body, options = RequestOptions())
}

/** POST /video/v1/live-streams */
public suspend fun LiveStreamsApi.createLiveStreamWithResponse(
    body: CreateLiveStreamRequest
): Pair<LiveStreamResponse, Response> {
    return this.createLiveStreamWithResponse(body = body, options = RequestOptions())
}

/** GET /video/v1/live-streams/{LIVE_STREAM_ID} */
public suspend fun LiveStreamsApi.getLiveStream(
    LIVESTREAMID: String
): LiveStreamResponse {
    return this.getLiveStream(LIVESTREAMID = LIVESTREAMID, options = RequestOptions())
}

/** GET /video/v1/live-streams/{LIVE_STREAM_ID} */
public suspend fun LiveStreamsApi.getLiveStreamWithResponse(
    LIVESTREAMID: String
): Pair<LiveStreamResponse, Response> {
    return this.getLiveStreamWithResponse(LIVESTREAMID = LIVESTREAMID, options = RequestOptions())
}

/** DELETE /video/v1/live-streams/{LIVE_STREAM_ID} */
public suspend fun LiveStreamsApi.deleteLiveStream(
    LIVESTREAMID: String
) {
    this.deleteLiveStream(LIVESTREAMID = LIVESTREAMID, options = RequestOptions())
}

/** DELETE /video/v1/live-streams/{LIVE_STREAM_ID} */
public suspend fun LiveStreamsApi.deleteLiveStreamWithResponse(
    LIVESTREAMID: String
): Response {
    return this.deleteLiveStreamWithResponse(LIVESTREAMID = LIVESTREAMID, options = RequestOptions())
}

/** PATCH /video/v1/live-streams/{LIVE_STREAM_ID} */
public suspend fun LiveStreamsApi.updateLiveStream(
    LIVESTREAMID: String,
    body: UpdateLiveStreamRequest
): LiveStreamResponse {
    return this.updateLiveStream(LIVESTREAMID = LIVESTREAMID, body = body, options = RequestOptions())
}

/** PATCH /video/v1/live-streams/{LIVE_STREAM_ID} */
public suspend fun LiveStreamsApi.updateLiveStreamWithResponse(
    LIVESTREAMID: String,
    body: UpdateLiveStreamRequest
): Pair<LiveStreamResponse, Response> {
    return this.updateLiveStreamWithResponse(LIVESTREAMID = LIVESTREAMID, body = body, options = RequestOptions())
}

/** POST /video/v1/live-streams/{LIVE_STREAM_ID}/playback-ids */
public suspend fun LiveStreamsApi.createLiveStreamPlaybackId(
    LIVESTREAMID: String,
    body: CreatePlaybackIDRequest
): CreatePlaybackIDResponse {
    return this.createLiveStreamPlaybackId(LIVESTREAMID = LIVESTREAMID, body = body, options = RequestOptions())
}

/** POST /video/v1/live-streams/{LIVE_STREAM_ID}/playback-ids */
public suspend fun LiveStreamsApi.createLiveStreamPlaybackIdWithResponse(
    LIVESTREAMID: String,
    body: CreatePlaybackIDRequest
): Pair<CreatePlaybackIDResponse, Response> {
    return this.createLiveStreamPlaybackIdWithResponse(LIVESTREAMID = LIVESTREAMID, body = body, options = RequestOptions())
}

/** GET /video/v1/live-streams/{LIVE_STREAM_ID}/playback-ids/{PLAYBACK_ID} */
public suspend fun LiveStreamsApi.getLiveStreamPlaybackId(
    LIVESTREAMID: String,
    PLAYBACKID: String
): GetLiveStreamPlaybackIDResponse {
    return this.getLiveStreamPlaybackId(LIVESTREAMID = LIVESTREAMID, PLAYBACKID = PLAYBACKID, options = RequestOptions())
}

/** GET /video/v1/live-streams/{LIVE_STREAM_ID}/playback-ids/{PLAYBACK_ID} */
public suspend fun LiveStreamsApi.getLiveStreamPlaybackIdWithResponse(
    LIVESTREAMID: String,
    PLAYBACKID: String
): Pair<GetLiveStreamPlaybackIDResponse, Response> {
    return this.getLiveStreamPlaybackIdWithResponse(LIVESTREAMID = LIVESTREAMID, PLAYBACKID = PLAYBACKID, options = RequestOptions())
}

/** DELETE /video/v1/live-streams/{LIVE_STREAM_ID}/playback-ids/{PLAYBACK_ID} */
public suspend fun LiveStreamsApi.deleteLiveStreamPlaybackId(
    LIVESTREAMID: String,
    PLAYBACKID: String
) {
    this.deleteLiveStreamPlaybackId(LIVESTREAMID = LIVESTREAMID, PLAYBACKID = PLAYBACKID, options = RequestOptions())
}

/** DELETE /video/v1/live-streams/{LIVE_STREAM_ID}/playback-ids/{PLAYBACK_ID} */
public suspend fun LiveStreamsApi.deleteLiveStreamPlaybackIdWithResponse(
    LIVESTREAMID: String,
    PLAYBACKID: String
): Response {
    return this.deleteLiveStreamPlaybackIdWithResponse(LIVESTREAMID = LIVESTREAMID, PLAYBACKID = PLAYBACKID, options = RequestOptions())
}

/** POST /video/v1/live-streams/{LIVE_STREAM_ID}/reset-stream-key */
public suspend fun LiveStreamsApi.resetStreamKey(
    LIVESTREAMID: String
): LiveStreamResponse {
    return this.resetStreamKey(LIVESTREAMID = LIVESTREAMID, options = RequestOptions())
}

/** POST /video/v1/live-streams/{LIVE_STREAM_ID}/reset-stream-key */
public suspend fun LiveStreamsApi.resetStreamKeyWithResponse(
    LIVESTREAMID: String
): Pair<LiveStreamResponse, Response> {
    return this.resetStreamKeyWithResponse(LIVESTREAMID = LIVESTREAMID, options = RequestOptions())
}

/** PUT /video/v1/live-streams/{LIVE_STREAM_ID}/complete */
public suspend fun LiveStreamsApi.signalLiveStreamComplete(
    LIVESTREAMID: String
): SignalLiveStreamCompleteResponse {
    return this.signalLiveStreamComplete(LIVESTREAMID = LIVESTREAMID, options = RequestOptions())
}

/** PUT /video/v1/live-streams/{LIVE_STREAM_ID}/complete */
public suspend fun LiveStreamsApi.signalLiveStreamCompleteWithResponse(
    LIVESTREAMID: String
): Pair<SignalLiveStreamCompleteResponse, Response> {
    return this.signalLiveStreamCompleteWithResponse(LIVESTREAMID = LIVESTREAMID, options = RequestOptions())
}

/** PUT /video/v1/live-streams/{LIVE_STREAM_ID}/disable */
public suspend fun LiveStreamsApi.disableLiveStream(
    LIVESTREAMID: String
): DisableLiveStreamResponse {
    return this.disableLiveStream(LIVESTREAMID = LIVESTREAMID, options = RequestOptions())
}

/** PUT /video/v1/live-streams/{LIVE_STREAM_ID}/disable */
public suspend fun LiveStreamsApi.disableLiveStreamWithResponse(
    LIVESTREAMID: String
): Pair<DisableLiveStreamResponse, Response> {
    return this.disableLiveStreamWithResponse(LIVESTREAMID = LIVESTREAMID, options = RequestOptions())
}

/** PUT /video/v1/live-streams/{LIVE_STREAM_ID}/enable */
public suspend fun LiveStreamsApi.enableLiveStream(
    LIVESTREAMID: String
): EnableLiveStreamResponse {
    return this.enableLiveStream(LIVESTREAMID = LIVESTREAMID, options = RequestOptions())
}

/** PUT /video/v1/live-streams/{LIVE_STREAM_ID}/enable */
public suspend fun LiveStreamsApi.enableLiveStreamWithResponse(
    LIVESTREAMID: String
): Pair<EnableLiveStreamResponse, Response> {
    return this.enableLiveStreamWithResponse(LIVESTREAMID = LIVESTREAMID, options = RequestOptions())
}

/** PUT /video/v1/live-streams/{LIVE_STREAM_ID}/embedded-subtitles */
public suspend fun LiveStreamsApi.updateLiveStreamEmbeddedSubtitles(
    LIVESTREAMID: String,
    body: UpdateLiveStreamEmbeddedSubtitlesRequest
): LiveStreamResponse {
    return this.updateLiveStreamEmbeddedSubtitles(LIVESTREAMID = LIVESTREAMID, body = body, options = RequestOptions())
}

/** PUT /video/v1/live-streams/{LIVE_STREAM_ID}/embedded-subtitles */
public suspend fun LiveStreamsApi.updateLiveStreamEmbeddedSubtitlesWithResponse(
    LIVESTREAMID: String,
    body: UpdateLiveStreamEmbeddedSubtitlesRequest
): Pair<LiveStreamResponse, Response> {
    return this.updateLiveStreamEmbeddedSubtitlesWithResponse(LIVESTREAMID = LIVESTREAMID, body = body, options = RequestOptions())
}

/** PUT /video/v1/live-streams/{LIVE_STREAM_ID}/generated-subtitles */
public suspend fun LiveStreamsApi.updateLiveStreamGeneratedSubtitles(
    LIVESTREAMID: String,
    body: UpdateLiveStreamGeneratedSubtitlesRequest
): LiveStreamResponse {
    return this.updateLiveStreamGeneratedSubtitles(LIVESTREAMID = LIVESTREAMID, body = body, options = RequestOptions())
}

/** PUT /video/v1/live-streams/{LIVE_STREAM_ID}/generated-subtitles */
public suspend fun LiveStreamsApi.updateLiveStreamGeneratedSubtitlesWithResponse(
    LIVESTREAMID: String,
    body: UpdateLiveStreamGeneratedSubtitlesRequest
): Pair<LiveStreamResponse, Response> {
    return this.updateLiveStreamGeneratedSubtitlesWithResponse(LIVESTREAMID = LIVESTREAMID, body = body, options = RequestOptions())
}

/** POST /video/v1/live-streams/{LIVE_STREAM_ID}/simulcast-targets */
public suspend fun LiveStreamsApi.createLiveStreamSimulcastTarget(
    LIVESTREAMID: String,
    body: CreateSimulcastTargetRequest
): SimulcastTargetResponse {
    return this.createLiveStreamSimulcastTarget(LIVESTREAMID = LIVESTREAMID, body = body, options = RequestOptions())
}

/** POST /video/v1/live-streams/{LIVE_STREAM_ID}/simulcast-targets */
public suspend fun LiveStreamsApi.createLiveStreamSimulcastTargetWithResponse(
    LIVESTREAMID: String,
    body: CreateSimulcastTargetRequest
): Pair<SimulcastTargetResponse, Response> {
    return this.createLiveStreamSimulcastTargetWithResponse(LIVESTREAMID = LIVESTREAMID, body = body, options = RequestOptions())
}

/** GET /video/v1/live-streams/{LIVE_STREAM_ID}/simulcast-targets/{SIMULCAST_TARGET_ID} */
public suspend fun LiveStreamsApi.getLiveStreamSimulcastTarget(
    LIVESTREAMID: String,
    SIMULCASTTARGETID: String
): SimulcastTargetResponse {
    return this.getLiveStreamSimulcastTarget(LIVESTREAMID = LIVESTREAMID, SIMULCASTTARGETID = SIMULCASTTARGETID, options = RequestOptions())
}

/** GET /video/v1/live-streams/{LIVE_STREAM_ID}/simulcast-targets/{SIMULCAST_TARGET_ID} */
public suspend fun LiveStreamsApi.getLiveStreamSimulcastTargetWithResponse(
    LIVESTREAMID: String,
    SIMULCASTTARGETID: String
): Pair<SimulcastTargetResponse, Response> {
    return this.getLiveStreamSimulcastTargetWithResponse(LIVESTREAMID = LIVESTREAMID, SIMULCASTTARGETID = SIMULCASTTARGETID, options = RequestOptions())
}

/** DELETE /video/v1/live-streams/{LIVE_STREAM_ID}/simulcast-targets/{SIMULCAST_TARGET_ID} */
public suspend fun LiveStreamsApi.deleteLiveStreamSimulcastTarget(
    LIVESTREAMID: String,
    SIMULCASTTARGETID: String
) {
    this.deleteLiveStreamSimulcastTarget(LIVESTREAMID = LIVESTREAMID, SIMULCASTTARGETID = SIMULCASTTARGETID, options = RequestOptions())
}

/** DELETE /video/v1/live-streams/{LIVE_STREAM_ID}/simulcast-targets/{SIMULCAST_TARGET_ID} */
public suspend fun LiveStreamsApi.deleteLiveStreamSimulcastTargetWithResponse(
    LIVESTREAMID: String,
    SIMULCASTTARGETID: String
): Response {
    return this.deleteLiveStreamSimulcastTargetWithResponse(LIVESTREAMID = LIVESTREAMID, SIMULCASTTARGETID = SIMULCASTTARGETID, options = RequestOptions())
}

/** PUT /video/v1/live-streams/{LIVE_STREAM_ID}/new-asset-settings/static-renditions */
public suspend fun LiveStreamsApi.updateLiveStreamNewAssetSettingsStaticRenditions(
    LIVESTREAMID: String,
    body: UpdateLiveStreamNewAssetSettingsStaticRenditionsRequest
): LiveStreamResponse {
    return this.updateLiveStreamNewAssetSettingsStaticRenditions(LIVESTREAMID = LIVESTREAMID, body = body, options = RequestOptions())
}

/** PUT /video/v1/live-streams/{LIVE_STREAM_ID}/new-asset-settings/static-renditions */
public suspend fun LiveStreamsApi.updateLiveStreamNewAssetSettingsStaticRenditionsWithResponse(
    LIVESTREAMID: String,
    body: UpdateLiveStreamNewAssetSettingsStaticRenditionsRequest
): Pair<LiveStreamResponse, Response> {
    return this.updateLiveStreamNewAssetSettingsStaticRenditionsWithResponse(LIVESTREAMID = LIVESTREAMID, body = body, options = RequestOptions())
}

/** DELETE /video/v1/live-streams/{LIVE_STREAM_ID}/new-asset-settings/static-renditions */
public suspend fun LiveStreamsApi.deleteLiveStreamNewAssetSettingsStaticRenditions(
    LIVESTREAMID: String
) {
    this.deleteLiveStreamNewAssetSettingsStaticRenditions(LIVESTREAMID = LIVESTREAMID, options = RequestOptions())
}

/** DELETE /video/v1/live-streams/{LIVE_STREAM_ID}/new-asset-settings/static-renditions */
public suspend fun LiveStreamsApi.deleteLiveStreamNewAssetSettingsStaticRenditionsWithResponse(
    LIVESTREAMID: String
): Response {
    return this.deleteLiveStreamNewAssetSettingsStaticRenditionsWithResponse(LIVESTREAMID = LIVESTREAMID, options = RequestOptions())
}
