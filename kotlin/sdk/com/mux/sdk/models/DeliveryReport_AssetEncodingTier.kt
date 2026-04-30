package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class DeliveryReport_AssetEncodingTier(
    public val raw: String,
) {
    @SerialName("smart") SMART("smart"),
    @SerialName("baseline") BASELINE("baseline"),
    @SerialName("premium") PREMIUM("premium"),
}
