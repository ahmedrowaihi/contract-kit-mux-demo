package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class AssetOptions_EncodingTier(
    public val raw: String,
) {
    @SerialName("smart") SMART("smart"),
    @SerialName("baseline") BASELINE("baseline"),
    @SerialName("premium") PREMIUM("premium"),
}
