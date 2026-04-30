package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class LiveStreamEmbeddedSubtitleRequest(
    public val name: String? = null,
    public val passthrough: String? = null,
    @SerialName("language_code") public val languageCode: String? = null,
    @SerialName("language_channel") public val languageChannel: LiveStreamEmbeddedSubtitleRequest_LanguageChannel? = null,
)
