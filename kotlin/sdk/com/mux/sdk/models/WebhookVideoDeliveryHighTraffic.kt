package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class WebhookVideoDeliveryHighTraffic(
    public val data: List<WebhookVideoDeliveryHighTraffic_Data>? = null,
    public val timeframe: List<Long>? = null,
    public val threshold: Long? = null,
    public val id: String? = null,
)
