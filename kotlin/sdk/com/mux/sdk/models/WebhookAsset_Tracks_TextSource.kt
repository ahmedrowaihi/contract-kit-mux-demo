package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class WebhookAsset_Tracks_TextSource(
    public val raw: String,
) {
    @SerialName("uploaded") UPLOADED("uploaded"),
    @SerialName("embedded") EMBEDDED("embedded"),
    @SerialName("generated_live") GENERATED_LIVE("generated_live"),
    @SerialName("generated_live_final") GENERATED_LIVE_FINAL("generated_live_final"),
    @SerialName("generated_vod") GENERATED_VOD("generated_vod"),
}
