package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class CreateTranslateAudioJobRequest(
    public val passthrough: String? = null,
    public val parameters: TranslateAudioJobParameters,
)
