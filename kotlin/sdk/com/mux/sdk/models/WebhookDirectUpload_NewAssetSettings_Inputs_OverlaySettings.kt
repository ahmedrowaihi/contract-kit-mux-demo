package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookDirectUpload_NewAssetSettings_Inputs_OverlaySettings(
    @SerialName("vertical_align") public val verticalAlign: WebhookDirectUpload_NewAssetSettings_Inputs_OverlaySettings_VerticalAlign? = null,
    @SerialName("vertical_margin") public val verticalMargin: String? = null,
    @SerialName("horizontal_align") public val horizontalAlign: WebhookDirectUpload_NewAssetSettings_Inputs_OverlaySettings_HorizontalAlign? = null,
    @SerialName("horizontal_margin") public val horizontalMargin: String? = null,
    public val width: String? = null,
    public val height: String? = null,
    public val opacity: String? = null,
)
