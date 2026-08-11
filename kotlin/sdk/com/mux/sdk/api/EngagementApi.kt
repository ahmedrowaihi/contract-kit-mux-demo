package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

public interface EngagementApi {
    /** GET /data/v1/engagement/assets/{ASSET_ID}/heatmap */
    suspend fun getEngagementHeatmapAsset(
        ASSETID: String,
        timeframe]: List<String>?,
        options: RequestOptions
    ): GetEngagementHeatmapResponse

    /** GET /data/v1/engagement/assets/{ASSET_ID}/heatmap */
    suspend fun getEngagementHeatmapAssetWithResponse(
        ASSETID: String,
        timeframe]: List<String>?,
        options: RequestOptions
    ): Pair<GetEngagementHeatmapResponse, Response>

    /** GET /data/v1/engagement/videos/{VIDEO_ID}/heatmap */
    suspend fun getEngagementHeatmapVideo(
        VIDEOID: String,
        timeframe]: List<String>?,
        options: RequestOptions
    ): GetEngagementHeatmapResponse

    /** GET /data/v1/engagement/videos/{VIDEO_ID}/heatmap */
    suspend fun getEngagementHeatmapVideoWithResponse(
        VIDEOID: String,
        timeframe]: List<String>?,
        options: RequestOptions
    ): Pair<GetEngagementHeatmapResponse, Response>

    /** GET /data/v1/engagement/playback-ids/{PLAYBACK_ID}/heatmap */
    suspend fun getEngagementHeatmapPlaybackId(
        PLAYBACKID: String,
        timeframe]: List<String>?,
        options: RequestOptions
    ): GetEngagementHeatmapResponse

    /** GET /data/v1/engagement/playback-ids/{PLAYBACK_ID}/heatmap */
    suspend fun getEngagementHeatmapPlaybackIdWithResponse(
        PLAYBACKID: String,
        timeframe]: List<String>?,
        options: RequestOptions
    ): Pair<GetEngagementHeatmapResponse, Response>

    /** GET /data/v1/engagement/assets/{ASSET_ID}/hotspots */
    suspend fun getEngagementHotspotsAsset(
        ASSETID: String,
        timeframe]: List<String>?,
        limit: Int?,
        orderDirection: GetEngagementHotspotsAsset_Param_OrderDirection?,
        options: RequestOptions
    ): GetEngagementHotspotsResponse

    /** GET /data/v1/engagement/assets/{ASSET_ID}/hotspots */
    suspend fun getEngagementHotspotsAssetWithResponse(
        ASSETID: String,
        timeframe]: List<String>?,
        limit: Int?,
        orderDirection: GetEngagementHotspotsAsset_Param_OrderDirection?,
        options: RequestOptions
    ): Pair<GetEngagementHotspotsResponse, Response>

    /** GET /data/v1/engagement/videos/{VIDEO_ID}/hotspots */
    suspend fun getEngagementHotspotsVideo(
        VIDEOID: String,
        timeframe]: List<String>?,
        limit: Int?,
        orderDirection: GetEngagementHotspotsVideo_Param_OrderDirection?,
        options: RequestOptions
    ): GetEngagementHotspotsResponse

    /** GET /data/v1/engagement/videos/{VIDEO_ID}/hotspots */
    suspend fun getEngagementHotspotsVideoWithResponse(
        VIDEOID: String,
        timeframe]: List<String>?,
        limit: Int?,
        orderDirection: GetEngagementHotspotsVideo_Param_OrderDirection?,
        options: RequestOptions
    ): Pair<GetEngagementHotspotsResponse, Response>

    /** GET /data/v1/engagement/playback-ids/{PLAYBACK_ID}/hotspots */
    suspend fun getEngagementHotspotsPlaybackId(
        PLAYBACKID: String,
        timeframe]: List<String>?,
        limit: Int?,
        orderDirection: GetEngagementHotspotsPlaybackId_Param_OrderDirection?,
        options: RequestOptions
    ): GetEngagementHotspotsResponse

    /** GET /data/v1/engagement/playback-ids/{PLAYBACK_ID}/hotspots */
    suspend fun getEngagementHotspotsPlaybackIdWithResponse(
        PLAYBACKID: String,
        timeframe]: List<String>?,
        limit: Int?,
        orderDirection: GetEngagementHotspotsPlaybackId_Param_OrderDirection?,
        options: RequestOptions
    ): Pair<GetEngagementHotspotsResponse, Response>
}
