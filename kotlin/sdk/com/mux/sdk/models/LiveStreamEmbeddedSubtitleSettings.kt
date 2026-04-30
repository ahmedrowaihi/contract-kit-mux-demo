package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class LiveStreamEmbeddedSubtitleSettings(
    public val name: String,
    public val passthrough: String? = null,
    @SerialName("language_code") public val languageCode: String,
    @SerialName("language_channel") public val languageChannel: LiveStreamEmbeddedSubtitleSettings_LanguageChannel,
)
