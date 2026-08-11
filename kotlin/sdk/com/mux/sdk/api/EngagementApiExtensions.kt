package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

/** GET /data/v1/engagement/assets/{ASSET_ID}/heatmap */
public suspend fun EngagementApi.getEngagementHeatmapAsset(
    ASSETID: String,
    timeframe]: List<String>?
): GetEngagementHeatmapResponse {
    return this.getEngagementHeatmapAsset(ASSETID = ASSETID, timeframe] = timeframe], options = RequestOptions())
}

/** GET /data/v1/engagement/assets/{ASSET_ID}/heatmap */
public suspend fun EngagementApi.getEngagementHeatmapAssetWithResponse(
    ASSETID: String,
    timeframe]: List<String>?
): Pair<GetEngagementHeatmapResponse, Response> {
    return this.getEngagementHeatmapAssetWithResponse(ASSETID = ASSETID, timeframe] = timeframe], options = RequestOptions())
}

/** GET /data/v1/engagement/videos/{VIDEO_ID}/heatmap */
public suspend fun EngagementApi.getEngagementHeatmapVideo(
    VIDEOID: String,
    timeframe]: List<String>?
): GetEngagementHeatmapResponse {
    return this.getEngagementHeatmapVideo(VIDEOID = VIDEOID, timeframe] = timeframe], options = RequestOptions())
}

/** GET /data/v1/engagement/videos/{VIDEO_ID}/heatmap */
public suspend fun EngagementApi.getEngagementHeatmapVideoWithResponse(
    VIDEOID: String,
    timeframe]: List<String>?
): Pair<GetEngagementHeatmapResponse, Response> {
    return this.getEngagementHeatmapVideoWithResponse(VIDEOID = VIDEOID, timeframe] = timeframe], options = RequestOptions())
}

/** GET /data/v1/engagement/playback-ids/{PLAYBACK_ID}/heatmap */
public suspend fun EngagementApi.getEngagementHeatmapPlaybackId(
    PLAYBACKID: String,
    timeframe]: List<String>?
): GetEngagementHeatmapResponse {
    return this.getEngagementHeatmapPlaybackId(PLAYBACKID = PLAYBACKID, timeframe] = timeframe], options = RequestOptions())
}

/** GET /data/v1/engagement/playback-ids/{PLAYBACK_ID}/heatmap */
public suspend fun EngagementApi.getEngagementHeatmapPlaybackIdWithResponse(
    PLAYBACKID: String,
    timeframe]: List<String>?
): Pair<GetEngagementHeatmapResponse, Response> {
    return this.getEngagementHeatmapPlaybackIdWithResponse(PLAYBACKID = PLAYBACKID, timeframe] = timeframe], options = RequestOptions())
}

/** GET /data/v1/engagement/assets/{ASSET_ID}/hotspots */
public suspend fun EngagementApi.getEngagementHotspotsAsset(
    ASSETID: String,
    timeframe]: List<String>?,
    limit: Int?,
    orderDirection: GetEngagementHotspotsAsset_Param_OrderDirection?
): GetEngagementHotspotsResponse {
    return this.getEngagementHotspotsAsset(ASSETID = ASSETID, timeframe] = timeframe], limit = limit, orderDirection = orderDirection, options = RequestOptions())
}

/** GET /data/v1/engagement/assets/{ASSET_ID}/hotspots */
public suspend fun EngagementApi.getEngagementHotspotsAssetWithResponse(
    ASSETID: String,
    timeframe]: List<String>?,
    limit: Int?,
    orderDirection: GetEngagementHotspotsAsset_Param_OrderDirection?
): Pair<GetEngagementHotspotsResponse, Response> {
    return this.getEngagementHotspotsAssetWithResponse(ASSETID = ASSETID, timeframe] = timeframe], limit = limit, orderDirection = orderDirection, options = RequestOptions())
}

/** GET /data/v1/engagement/videos/{VIDEO_ID}/hotspots */
public suspend fun EngagementApi.getEngagementHotspotsVideo(
    VIDEOID: String,
    timeframe]: List<String>?,
    limit: Int?,
    orderDirection: GetEngagementHotspotsVideo_Param_OrderDirection?
): GetEngagementHotspotsResponse {
    return this.getEngagementHotspotsVideo(VIDEOID = VIDEOID, timeframe] = timeframe], limit = limit, orderDirection = orderDirection, options = RequestOptions())
}

/** GET /data/v1/engagement/videos/{VIDEO_ID}/hotspots */
public suspend fun EngagementApi.getEngagementHotspotsVideoWithResponse(
    VIDEOID: String,
    timeframe]: List<String>?,
    limit: Int?,
    orderDirection: GetEngagementHotspotsVideo_Param_OrderDirection?
): Pair<GetEngagementHotspotsResponse, Response> {
    return this.getEngagementHotspotsVideoWithResponse(VIDEOID = VIDEOID, timeframe] = timeframe], limit = limit, orderDirection = orderDirection, options = RequestOptions())
}

/** GET /data/v1/engagement/playback-ids/{PLAYBACK_ID}/hotspots */
public suspend fun EngagementApi.getEngagementHotspotsPlaybackId(
    PLAYBACKID: String,
    timeframe]: List<String>?,
    limit: Int?,
    orderDirection: GetEngagementHotspotsPlaybackId_Param_OrderDirection?
): GetEngagementHotspotsResponse {
    return this.getEngagementHotspotsPlaybackId(PLAYBACKID = PLAYBACKID, timeframe] = timeframe], limit = limit, orderDirection = orderDirection, options = RequestOptions())
}

/** GET /data/v1/engagement/playback-ids/{PLAYBACK_ID}/hotspots */
public suspend fun EngagementApi.getEngagementHotspotsPlaybackIdWithResponse(
    PLAYBACKID: String,
    timeframe]: List<String>?,
    limit: Int?,
    orderDirection: GetEngagementHotspotsPlaybackId_Param_OrderDirection?
): Pair<GetEngagementHotspotsResponse, Response> {
    return this.getEngagementHotspotsPlaybackIdWithResponse(PLAYBACKID = PLAYBACKID, timeframe] = timeframe], limit = limit, orderDirection = orderDirection, options = RequestOptions())
}
