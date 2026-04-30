package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class WebhookSummarizeJob_Resources(
    public val assets: List<WebhookSummarizeJob_Resources_Assets>,
)
