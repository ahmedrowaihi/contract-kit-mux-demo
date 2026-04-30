package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class WebhookDirectUpload_NewAssetSettings_Inputs_TextType(
    public val raw: String,
) {
    @SerialName("subtitles") SUBTITLES("subtitles"),
}
