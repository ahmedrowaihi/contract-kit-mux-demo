package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class WebhookSummarizeJob_Outputs(
    public val title: String,
    public val description: String,
    public val tags: List<String>,
)
