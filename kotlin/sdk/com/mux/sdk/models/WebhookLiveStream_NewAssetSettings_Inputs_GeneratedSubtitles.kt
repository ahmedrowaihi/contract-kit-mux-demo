package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookLiveStream_NewAssetSettings_Inputs_GeneratedSubtitles(
    public val name: String? = null,
    public val passthrough: String? = null,
    @SerialName("language_code") public val languageCode: WebhookLiveStream_NewAssetSettings_Inputs_GeneratedSubtitles_LanguageCode? = null,
)
