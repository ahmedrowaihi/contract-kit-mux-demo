package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

/** GET /video/v1/delivery-usage */
public suspend fun DeliveryUsageApi.listDeliveryUsage(
    page: Int?,
    limit: Int?,
    assetId: String?,
    liveStreamId: String?,
    timeframe]: List<String>?
): ListDeliveryUsageResponse {
    return this.listDeliveryUsage(page = page, limit = limit, assetId = assetId, liveStreamId = liveStreamId, timeframe] = timeframe], options = RequestOptions())
}

/** GET /video/v1/delivery-usage */
public suspend fun DeliveryUsageApi.listDeliveryUsageWithResponse(
    page: Int?,
    limit: Int?,
    assetId: String?,
    liveStreamId: String?,
    timeframe]: List<String>?
): Pair<ListDeliveryUsageResponse, Response> {
    return this.listDeliveryUsageWithResponse(page = page, limit = limit, assetId = assetId, liveStreamId = liveStreamId, timeframe] = timeframe], options = RequestOptions())
}
