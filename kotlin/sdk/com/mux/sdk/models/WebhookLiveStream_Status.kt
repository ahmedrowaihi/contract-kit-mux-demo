package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class WebhookLiveStream_Status(
    public val raw: String,
) {
    @SerialName("active") ACTIVE("active"),
    @SerialName("idle") IDLE("idle"),
    @SerialName("disabled") DISABLED("disabled"),
}
