package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class WebhookTranslateCaptionsJob_Status(
    public val raw: String,
) {
    @SerialName("pending") PENDING("pending"),
    @SerialName("processing") PROCESSING("processing"),
    @SerialName("completed") COMPLETED("completed"),
    @SerialName("errored") ERRORED("errored"),
    @SerialName("cancelled") CANCELLED("cancelled"),
}
