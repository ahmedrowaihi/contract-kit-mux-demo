package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class ListTranscriptionVocabulariesResponse(
    public val data: List<TranscriptionVocabulary>? = null,
)
