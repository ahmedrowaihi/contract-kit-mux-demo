package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class WebhookAsset_StaticRenditions_Files_Ext(
    public val raw: String,
) {
    @SerialName("mp4") MP4("mp4"),
    @SerialName("m4a") M4A("m4a"),
}
