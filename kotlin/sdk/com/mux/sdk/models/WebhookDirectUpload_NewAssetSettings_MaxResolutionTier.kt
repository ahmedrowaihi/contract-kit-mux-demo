package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class WebhookDirectUpload_NewAssetSettings_MaxResolutionTier(
    public val raw: String,
) {
    @SerialName("1080p") _1080P("1080p"),
    @SerialName("1440p") _1440P("1440p"),
    @SerialName("2160p") _2160P("2160p"),
}
