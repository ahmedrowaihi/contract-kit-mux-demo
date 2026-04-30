package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class WebhookSimulcastTarget_Status(
    public val raw: String,
) {
    @SerialName("idle") IDLE("idle"),
    @SerialName("starting") STARTING("starting"),
    @SerialName("broadcasting") BROADCASTING("broadcasting"),
    @SerialName("errored") ERRORED("errored"),
}
