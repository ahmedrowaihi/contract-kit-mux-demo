package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class WebhookLiveStream_NewAssetSettings_StaticRenditions(
    public val resolution: WebhookLiveStream_NewAssetSettings_StaticRenditions_Resolution,
    public val passthrough: String? = null,
)
