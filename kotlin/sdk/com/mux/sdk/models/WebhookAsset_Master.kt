package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class WebhookAsset_Master(
    public val status: WebhookAsset_Master_Status? = null,
    public val url: String? = null,
)
