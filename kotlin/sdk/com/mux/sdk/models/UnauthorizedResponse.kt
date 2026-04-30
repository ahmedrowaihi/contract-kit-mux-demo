package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class UnauthorizedResponse(
    public val error: UnauthorizedResponse_Error,
)
