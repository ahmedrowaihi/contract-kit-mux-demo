package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class WebhookTranslateCaptionsJob_Errors(
    public val type: String,
    public val message: String,
    public val retryable: Boolean? = null,
)
