package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookLiveStream_EmbeddedSubtitles(
    public val name: String,
    public val passthrough: String? = null,
    @SerialName("language_code") public val languageCode: String,
    @SerialName("language_channel") public val languageChannel: WebhookLiveStream_EmbeddedSubtitles_LanguageChannel,
)
