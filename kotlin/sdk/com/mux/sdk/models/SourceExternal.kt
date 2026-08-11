package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class SourceExternal(
    public val via: SourceExternal_Via,
)
