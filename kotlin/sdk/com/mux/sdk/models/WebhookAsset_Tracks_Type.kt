package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class WebhookAsset_Tracks_Type(
    public val raw: String,
) {
    @SerialName("video") VIDEO("video"),
    @SerialName("audio") AUDIO("audio"),
    @SerialName("text") TEXT("text"),
}
