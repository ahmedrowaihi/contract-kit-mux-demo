package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookLiveStream_GeneratedSubtitles(
    public val name: String,
    public val passthrough: String? = null,
    @SerialName("language_code") public val languageCode: WebhookLiveStream_GeneratedSubtitles_LanguageCode,
    @SerialName("transcription_vocabulary_ids") public val transcriptionVocabularyIds: List<String>? = null,
)
