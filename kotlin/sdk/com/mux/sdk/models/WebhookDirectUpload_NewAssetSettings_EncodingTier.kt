package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class WebhookDirectUpload_NewAssetSettings_EncodingTier(
    public val raw: String,
) {
    @SerialName("smart") SMART("smart"),
    @SerialName("baseline") BASELINE("baseline"),
    @SerialName("premium") PREMIUM("premium"),
}
