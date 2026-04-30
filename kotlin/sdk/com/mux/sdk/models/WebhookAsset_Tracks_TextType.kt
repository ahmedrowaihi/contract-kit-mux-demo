package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class WebhookAsset_Tracks_TextType(
    public val raw: String,
) {
    @SerialName("subtitles") SUBTITLES("subtitles"),
}
