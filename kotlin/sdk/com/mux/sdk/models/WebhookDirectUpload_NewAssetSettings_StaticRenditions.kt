package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class WebhookDirectUpload_NewAssetSettings_StaticRenditions(
    public val resolution: WebhookDirectUpload_NewAssetSettings_StaticRenditions_Resolution,
    public val passthrough: String? = null,
)
