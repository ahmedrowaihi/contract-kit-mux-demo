package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class WebhookDirectUpload_NewAssetSettings_Inputs_OverlaySettings_VerticalAlign(
    public val raw: String,
) {
    @SerialName("top") TOP("top"),
    @SerialName("middle") MIDDLE("middle"),
    @SerialName("bottom") BOTTOM("bottom"),
}
