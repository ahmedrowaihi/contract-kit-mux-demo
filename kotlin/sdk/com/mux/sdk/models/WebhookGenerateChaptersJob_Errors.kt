package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class WebhookGenerateChaptersJob_Errors(
    public val type: String,
    public val message: String,
    public val retryable: Boolean? = null,
)
