package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class WebhookAsset_NonStandardInputReasons_VideoBitrate(
    public val raw: String,
) {
    @SerialName("high") HIGH("high"),
}
