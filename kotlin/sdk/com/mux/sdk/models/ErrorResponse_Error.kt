package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class ErrorResponse_Error(
    public val type: String,
    public val message: String,
)
