package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

public interface DeliveryUsageApi {
    /** GET /video/v1/delivery-usage */
    suspend fun listDeliveryUsage(
        page: Int?,
        limit: Int?,
        assetId: String?,
        liveStreamId: String?,
        timeframe]: List<String>?,
        options: RequestOptions
    ): ListDeliveryUsageResponse

    /** GET /video/v1/delivery-usage */
    suspend fun listDeliveryUsageWithResponse(
        page: Int?,
        limit: Int?,
        assetId: String?,
        liveStreamId: String?,
        timeframe]: List<String>?,
        options: RequestOptions
    ): Pair<ListDeliveryUsageResponse, Response>
}
