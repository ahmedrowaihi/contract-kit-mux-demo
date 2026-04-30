package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class JobError(
    public val type: String,
    public val message: String,
    public val retryable: Boolean? = null,
)
