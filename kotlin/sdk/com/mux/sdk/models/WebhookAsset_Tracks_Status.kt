package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class WebhookAsset_Tracks_Status(
    public val raw: String,
) {
    @SerialName("preparing") PREPARING("preparing"),
    @SerialName("ready") READY("ready"),
    @SerialName("errored") ERRORED("errored"),
    @SerialName("deleted") DELETED("deleted"),
}
