package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class SourceMuxApiGenerateSubtitlesParams(
    @SerialName("language_code") public val languageCode: String? = null,
    @SerialName("source_audio_language") public val sourceAudioLanguage: String? = null,
)
