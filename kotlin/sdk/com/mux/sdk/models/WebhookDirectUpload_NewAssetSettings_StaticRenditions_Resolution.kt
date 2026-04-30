package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class WebhookDirectUpload_NewAssetSettings_StaticRenditions_Resolution(
    public val raw: String,
) {
    @SerialName("highest") HIGHEST("highest"),
    @SerialName("audio-only") AUDIO_ONLY("audio-only"),
    @SerialName("2160p") _2160P("2160p"),
    @SerialName("1440p") _1440P("1440p"),
    @SerialName("1080p") _1080P("1080p"),
    @SerialName("720p") _720P("720p"),
    @SerialName("540p") _540P("540p"),
    @SerialName("480p") _480P("480p"),
    @SerialName("360p") _360P("360p"),
    @SerialName("270p") _270P("270p"),
}
