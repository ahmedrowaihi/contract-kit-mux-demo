package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class WebhookAsset_StaticRenditions(
    public val status: WebhookAsset_StaticRenditions_Status? = null,
    public val files: List<WebhookAsset_StaticRenditions_Files>? = null,
)
