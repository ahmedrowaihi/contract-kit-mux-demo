package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class SigningKeyResponse(
    public val data: SigningKey,
)
