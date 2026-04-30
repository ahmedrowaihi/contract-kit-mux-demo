package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class ListSigningKeysResponse(
    public val data: List<SigningKey>,
)
