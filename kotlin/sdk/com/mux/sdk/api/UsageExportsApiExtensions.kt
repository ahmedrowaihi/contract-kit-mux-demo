package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

/** GET /system/v1/usage/exports */
public suspend fun UsageExportsApi.listUsageExports(
    limit: Int?,
    page: Int?,
    timeframe]: List<String>?,
    downloadUrlTtl: Int?
): ListUsageExportsResponse {
    return this.listUsageExports(limit = limit, page = page, timeframe] = timeframe], downloadUrlTtl = downloadUrlTtl, options = RequestOptions())
}

/** GET /system/v1/usage/exports */
public suspend fun UsageExportsApi.listUsageExportsWithResponse(
    limit: Int?,
    page: Int?,
    timeframe]: List<String>?,
    downloadUrlTtl: Int?
): Pair<ListUsageExportsResponse, Response> {
    return this.listUsageExportsWithResponse(limit = limit, page = page, timeframe] = timeframe], downloadUrlTtl = downloadUrlTtl, options = RequestOptions())
}
