package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class CreateFindScenesJobRequest(
    public val passthrough: String? = null,
    public val parameters: FindScenesJobParameters,
)
