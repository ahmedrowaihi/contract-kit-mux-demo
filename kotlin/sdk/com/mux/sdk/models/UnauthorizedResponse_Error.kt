package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class UnauthorizedResponse_Error(
    public val type: String,
    public val messages: List<String>,
)
