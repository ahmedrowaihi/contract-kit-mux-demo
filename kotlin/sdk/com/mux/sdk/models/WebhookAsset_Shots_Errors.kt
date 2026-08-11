package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class WebhookAsset_Shots_Errors(
    public val type: String? = null,
    public val messages: List<String>? = null,
)
