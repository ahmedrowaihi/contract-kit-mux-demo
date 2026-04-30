package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class WebhookDirectUpload_Status(
    public val raw: String,
) {
    @SerialName("waiting") WAITING("waiting"),
    @SerialName("asset_created") ASSET_CREATED("asset_created"),
    @SerialName("errored") ERRORED("errored"),
    @SerialName("cancelled") CANCELLED("cancelled"),
    @SerialName("timed_out") TIMED_OUT("timed_out"),
}
