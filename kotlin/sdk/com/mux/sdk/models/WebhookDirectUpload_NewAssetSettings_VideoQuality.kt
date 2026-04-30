package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class WebhookDirectUpload_NewAssetSettings_VideoQuality(
    public val raw: String,
) {
    @SerialName("basic") BASIC("basic"),
    @SerialName("plus") PLUS("plus"),
    @SerialName("premium") PREMIUM("premium"),
}
