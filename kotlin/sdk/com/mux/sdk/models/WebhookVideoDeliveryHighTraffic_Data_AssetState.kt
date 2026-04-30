package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class WebhookVideoDeliveryHighTraffic_Data_AssetState(
    public val raw: String,
) {
    @SerialName("ready") READY("ready"),
    @SerialName("errored") ERRORED("errored"),
    @SerialName("deleted") DELETED("deleted"),
}
