package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

/** GET /data/v1/video-views */
public suspend fun VideoViewsApi.listVideoViews(
    limit: Int?,
    page: Int?,
    viewerId: String?,
    errorId: Int?,
    orderDirection: ListVideoViews_Param_OrderDirection?,
    filters]: List<String>?,
    metricFilters]: List<String>?,
    timeframe]: List<String>?
): ListVideoViewsResponse {
    return this.listVideoViews(limit = limit, page = page, viewerId = viewerId, errorId = errorId, orderDirection = orderDirection, filters] = filters], metricFilters] = metricFilters], timeframe] = timeframe], options = RequestOptions())
}

/** GET /data/v1/video-views */
public suspend fun VideoViewsApi.listVideoViewsWithResponse(
    limit: Int?,
    page: Int?,
    viewerId: String?,
    errorId: Int?,
    orderDirection: ListVideoViews_Param_OrderDirection?,
    filters]: List<String>?,
    metricFilters]: List<String>?,
    timeframe]: List<String>?
): Pair<ListVideoViewsResponse, Response> {
    return this.listVideoViewsWithResponse(limit = limit, page = page, viewerId = viewerId, errorId = errorId, orderDirection = orderDirection, filters] = filters], metricFilters] = metricFilters], timeframe] = timeframe], options = RequestOptions())
}

/** GET /data/v1/video-views/{VIDEO_VIEW_ID} */
public suspend fun VideoViewsApi.getVideoView(
    VIDEOVIEWID: String
): VideoViewResponse {
    return this.getVideoView(VIDEOVIEWID = VIDEOVIEWID, options = RequestOptions())
}

/** GET /data/v1/video-views/{VIDEO_VIEW_ID} */
public suspend fun VideoViewsApi.getVideoViewWithResponse(
    VIDEOVIEWID: String
): Pair<VideoViewResponse, Response> {
    return this.getVideoViewWithResponse(VIDEOVIEWID = VIDEOVIEWID, options = RequestOptions())
}
