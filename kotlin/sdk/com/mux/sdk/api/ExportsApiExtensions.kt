package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

/** GET /data/v1/exports */
public suspend fun ExportsApi.listExports(): ListExportsResponse {
    return this.listExports(options = RequestOptions())
}

/** GET /data/v1/exports */
public suspend fun ExportsApi.listExportsWithResponse(): Pair<ListExportsResponse, Response> {
    return this.listExportsWithResponse(options = RequestOptions())
}

/** GET /data/v1/exports/views */
public suspend fun ExportsApi.listExportsViews(): ListVideoViewExportsResponse {
    return this.listExportsViews(options = RequestOptions())
}

/** GET /data/v1/exports/views */
public suspend fun ExportsApi.listExportsViewsWithResponse(): Pair<ListVideoViewExportsResponse, Response> {
    return this.listExportsViewsWithResponse(options = RequestOptions())
}
