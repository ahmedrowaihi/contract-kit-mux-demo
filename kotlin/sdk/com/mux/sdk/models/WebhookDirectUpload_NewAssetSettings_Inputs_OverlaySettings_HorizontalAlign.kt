package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class WebhookDirectUpload_NewAssetSettings_Inputs_OverlaySettings_HorizontalAlign(
    public val raw: String,
) {
    @SerialName("left") LEFT("left"),
    @SerialName("center") CENTER("center"),
    @SerialName("right") RIGHT("right"),
}
