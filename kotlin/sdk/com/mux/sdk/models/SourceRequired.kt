package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class SourceRequired(
    public val via: SourceRequired_Via,
)
