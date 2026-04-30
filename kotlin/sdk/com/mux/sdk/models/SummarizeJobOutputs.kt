package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class SummarizeJobOutputs(
    public val title: String,
    public val description: String,
    public val tags: List<String>,
)
