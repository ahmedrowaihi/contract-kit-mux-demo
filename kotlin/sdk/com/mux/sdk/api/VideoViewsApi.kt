package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

public interface VideoViewsApi {
    /** GET /data/v1/video-views */
    suspend fun listVideoViews(
        limit: Int?,
        page: Int?,
        viewerId: String?,
        errorId: Int?,
        orderDirection: ListVideoViews_Param_OrderDirection?,
        filters]: List<String>?,
        metricFilters]: List<String>?,
        timeframe]: List<String>?,
        options: RequestOptions
    ): ListVideoViewsResponse

    /** GET /data/v1/video-views */
    suspend fun listVideoViewsWithResponse(
        limit: Int?,
        page: Int?,
        viewerId: String?,
        errorId: Int?,
        orderDirection: ListVideoViews_Param_OrderDirection?,
        filters]: List<String>?,
        metricFilters]: List<String>?,
        timeframe]: List<String>?,
        options: RequestOptions
    ): Pair<ListVideoViewsResponse, Response>

    /** GET /data/v1/video-views/{VIDEO_VIEW_ID} */
    suspend fun getVideoView(
        VIDEOVIEWID: String,
        options: RequestOptions
    ): VideoViewResponse

    /** GET /data/v1/video-views/{VIDEO_VIEW_ID} */
    suspend fun getVideoViewWithResponse(
        VIDEOVIEWID: String,
        options: RequestOptions
    ): Pair<VideoViewResponse, Response>
}
