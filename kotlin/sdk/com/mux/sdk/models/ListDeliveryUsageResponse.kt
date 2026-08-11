package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class ListDeliveryUsageResponse(
    public val data: List<DeliveryReport>,
    public val timeframe: List<Long>,
    public val limit: Long,
    public val page: Int,
)
