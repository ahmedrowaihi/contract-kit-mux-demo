package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class UpdateLiveStreamNewAssetSettings_VideoQuality(
    public val raw: String,
) {
    @SerialName("plus") PLUS("plus"),
    @SerialName("premium") PREMIUM("premium"),
}
