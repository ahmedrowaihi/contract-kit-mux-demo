package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class AssetGeneratedSubtitleSettings(
    public val name: String? = null,
    public val passthrough: String? = null,
    @SerialName("language_code") public val languageCode: AssetGeneratedSubtitleSettings_LanguageCode? = null,
)
