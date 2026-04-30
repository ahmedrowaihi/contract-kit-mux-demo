package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class WebhookTranslateCaptionsJob_Resources(
    public val assets: List<WebhookTranslateCaptionsJob_Resources_Assets>,
)
