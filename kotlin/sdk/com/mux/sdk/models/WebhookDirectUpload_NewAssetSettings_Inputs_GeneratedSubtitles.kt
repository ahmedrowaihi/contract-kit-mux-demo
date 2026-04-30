package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookDirectUpload_NewAssetSettings_Inputs_GeneratedSubtitles(
    public val name: String? = null,
    public val passthrough: String? = null,
    @SerialName("language_code") public val languageCode: WebhookDirectUpload_NewAssetSettings_Inputs_GeneratedSubtitles_LanguageCode? = null,
)
