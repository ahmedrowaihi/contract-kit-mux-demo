package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

public interface ViewAndViewerCountsApi {
    /** GET /counts */
    suspend fun getEngagementCounts(
        TOKEN: String?,
        options: RequestOptions
    ): StatsCountsResponse

    /** GET /counts */
    suspend fun getEngagementCountsWithResponse(
        TOKEN: String?,
        options: RequestOptions
    ): Pair<StatsCountsResponse, Response>
}
