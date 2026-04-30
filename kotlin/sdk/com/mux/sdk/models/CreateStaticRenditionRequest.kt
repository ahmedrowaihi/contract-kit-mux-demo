package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class CreateStaticRenditionRequest(
    public val resolution: CreateStaticRenditionRequest_Resolution,
    public val passthrough: String? = null,
)
