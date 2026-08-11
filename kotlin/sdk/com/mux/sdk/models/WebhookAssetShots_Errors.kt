package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class WebhookAssetShots_Errors(
    public val type: String? = null,
    public val messages: List<String>? = null,
)
