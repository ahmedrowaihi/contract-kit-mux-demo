package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class WebhookAssetWarning_Warning(
    public val type: String? = null,
    public val message: String? = null,
)
