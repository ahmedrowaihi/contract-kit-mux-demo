package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

/** GET /system/v1/whoami */
public suspend fun UtilitiesApi.getWhoami(): WhoAmIResponse {
    return this.getWhoami(options = RequestOptions())
}

/** GET /system/v1/whoami */
public suspend fun UtilitiesApi.getWhoamiWithResponse(): Pair<WhoAmIResponse, Response> {
    return this.getWhoamiWithResponse(options = RequestOptions())
}
