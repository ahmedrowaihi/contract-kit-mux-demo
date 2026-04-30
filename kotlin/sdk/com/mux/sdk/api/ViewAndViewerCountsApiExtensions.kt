package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

/** GET /counts */
public suspend fun ViewAndViewerCountsApi.getEngagementCounts(
    TOKEN: String?
): StatsCountsResponse {
    return this.getEngagementCounts(TOKEN = TOKEN, options = RequestOptions())
}

/** GET /counts */
public suspend fun ViewAndViewerCountsApi.getEngagementCountsWithResponse(
    TOKEN: String?
): Pair<StatsCountsResponse, Response> {
    return this.getEngagementCountsWithResponse(TOKEN = TOKEN, options = RequestOptions())
}
