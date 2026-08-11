package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

public interface UsageExportsApi {
    /** GET /system/v1/usage/exports */
    suspend fun listUsageExports(
        limit: Int?,
        page: Int?,
        timeframe]: List<String>?,
        downloadUrlTtl: Int?,
        options: RequestOptions
    ): ListUsageExportsResponse

    /** GET /system/v1/usage/exports */
    suspend fun listUsageExportsWithResponse(
        limit: Int?,
        page: Int?,
        timeframe]: List<String>?,
        downloadUrlTtl: Int?,
        options: RequestOptions
    ): Pair<ListUsageExportsResponse, Response>
}
