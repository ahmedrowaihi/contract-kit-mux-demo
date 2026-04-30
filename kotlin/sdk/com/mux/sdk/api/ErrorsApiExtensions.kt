package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

/** GET /data/v1/errors */
public suspend fun ErrorsApi.listErrors(
    filters]: List<String>?,
    metricFilters]: List<String>?,
    timeframe]: List<String>?
): ListErrorsResponse {
    return this.listErrors(filters] = filters], metricFilters] = metricFilters], timeframe] = timeframe], options = RequestOptions())
}

/** GET /data/v1/errors */
public suspend fun ErrorsApi.listErrorsWithResponse(
    filters]: List<String>?,
    metricFilters]: List<String>?,
    timeframe]: List<String>?
): Pair<ListErrorsResponse, Response> {
    return this.listErrorsWithResponse(filters] = filters], metricFilters] = metricFilters], timeframe] = timeframe], options = RequestOptions())
}
