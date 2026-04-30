package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class WebhookAsset_Progress_State(
    public val raw: String,
) {
    @SerialName("ingesting") INGESTING("ingesting"),
    @SerialName("transcoding") TRANSCODING("transcoding"),
    @SerialName("completed") COMPLETED("completed"),
    @SerialName("live") LIVE("live"),
    @SerialName("errored") ERRORED("errored"),
}
