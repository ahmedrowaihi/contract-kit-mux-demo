package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class SourceWorkflow(
    public val via: SourceWorkflow_Via,
    public val binding: String,
)
