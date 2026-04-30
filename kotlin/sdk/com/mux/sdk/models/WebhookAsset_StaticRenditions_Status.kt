package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class WebhookAsset_StaticRenditions_Status(
    public val raw: String,
) {
    @SerialName("ready") READY("ready"),
    @SerialName("preparing") PREPARING("preparing"),
    @SerialName("disabled") DISABLED("disabled"),
    @SerialName("errored") ERRORED("errored"),
}
