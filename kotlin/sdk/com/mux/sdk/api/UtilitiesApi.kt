package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

public interface UtilitiesApi {
    /** GET /system/v1/whoami */
    suspend fun getWhoami(
        options: RequestOptions
    ): WhoAmIResponse

    /** GET /system/v1/whoami */
    suspend fun getWhoamiWithResponse(
        options: RequestOptions
    ): Pair<WhoAmIResponse, Response>
}
