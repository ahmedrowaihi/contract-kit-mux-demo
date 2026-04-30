package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class TranscriptionVocabulary(
    public val id: String,
    public val name: String? = null,
    public val phrases: List<TranscriptionVocabularyPhrase>? = null,
    public val passthrough: String? = null,
    @SerialName("created_at") public val createdAt: String,
    @SerialName("updated_at") public val updatedAt: String,
)
