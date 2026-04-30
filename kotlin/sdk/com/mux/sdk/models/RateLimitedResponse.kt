package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class RateLimitedResponse(
    public val errors: List<String>,
)
