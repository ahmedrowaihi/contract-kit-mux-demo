package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class LiveStreamGeneratedSubtitleSettings(
    public val name: String,
    public val passthrough: String? = null,
    @SerialName("language_code") public val languageCode: LiveStreamGeneratedSubtitleSettings_LanguageCode,
    @SerialName("transcription_vocabulary_ids") public val transcriptionVocabularyIds: List<String>? = null,
)
