package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class CreateTranscriptionVocabularyRequest(
    public val name: String? = null,
    public val phrases: List<TranscriptionVocabularyPhrase>,
    public val passthrough: String? = null,
)
