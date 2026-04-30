package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class WebhookAssetStaticRendition_Error(
    public val type: String? = null,
    public val messages: List<String>? = null,
)
