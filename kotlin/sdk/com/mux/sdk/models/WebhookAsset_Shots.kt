package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookAsset_Shots(
    public val status: WebhookAsset_Shots_Status,
    @SerialName("shots_manifest_url") public val shotsManifestUrl: String? = null,
    public val errors: WebhookAsset_Shots_Errors? = null,
)
