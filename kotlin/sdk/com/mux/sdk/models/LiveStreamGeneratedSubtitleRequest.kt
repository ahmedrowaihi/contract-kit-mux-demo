package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class LiveStreamGeneratedSubtitleRequest(
    public val name: String? = null,
    public val passthrough: String? = null,
    @SerialName("language_code") public val languageCode: LiveStreamGeneratedSubtitleRequest_LanguageCode? = null,
    @SerialName("transcription_vocabulary_ids") public val transcriptionVocabularyIds: List<String>? = null,
)
