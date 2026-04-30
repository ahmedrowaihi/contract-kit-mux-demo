package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

public interface ExportsApi {
    /** GET /data/v1/exports */
    suspend fun listExports(
        options: RequestOptions
    ): ListExportsResponse

    /** GET /data/v1/exports */
    suspend fun listExportsWithResponse(
        options: RequestOptions
    ): Pair<ListExportsResponse, Response>

    /** GET /data/v1/exports/views */
    suspend fun listExportsViews(
        options: RequestOptions
    ): ListVideoViewExportsResponse

    /** GET /data/v1/exports/views */
    suspend fun listExportsViewsWithResponse(
        options: RequestOptions
    ): Pair<ListVideoViewExportsResponse, Response>
}
