package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class TranscriptionVocabularyResponse(
    public val data: TranscriptionVocabulary,
)
