package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class WebhookAsset_RecordingTimes_Type(
    public val raw: String,
) {
    @SerialName("content") CONTENT("content"),
    @SerialName("slate") SLATE("slate"),
}
