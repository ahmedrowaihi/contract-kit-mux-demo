package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class CreateModerateJobRequest(
    public val passthrough: String? = null,
    public val parameters: ModerateJobParameters,
)
