package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class WebhookVideoDeliveryHighTraffic_Data_AssetVideoQuality(
    public val raw: String,
) {
    @SerialName("basic") BASIC("basic"),
    @SerialName("plus") PLUS("plus"),
    @SerialName("premium") PREMIUM("premium"),
}
