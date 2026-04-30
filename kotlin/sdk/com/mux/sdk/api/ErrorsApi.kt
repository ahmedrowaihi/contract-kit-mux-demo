package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

public interface ErrorsApi {
    /** GET /data/v1/errors */
    suspend fun listErrors(
        filters]: List<String>?,
        metricFilters]: List<String>?,
        timeframe]: List<String>?,
        options: RequestOptions
    ): ListErrorsResponse

    /** GET /data/v1/errors */
    suspend fun listErrorsWithResponse(
        filters]: List<String>?,
        metricFilters]: List<String>?,
        timeframe]: List<String>?,
        options: RequestOptions
    ): Pair<ListErrorsResponse, Response>
}
