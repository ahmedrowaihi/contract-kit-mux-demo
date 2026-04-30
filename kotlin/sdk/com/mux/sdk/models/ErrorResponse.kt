package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class ErrorResponse(
    public val error: ErrorResponse_Error,
)
