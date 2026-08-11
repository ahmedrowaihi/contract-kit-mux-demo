package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookAssetShots(
    public val status: WebhookAssetShots_Status,
    @SerialName("shots_manifest_url") public val shotsManifestUrl: String? = null,
    public val errors: WebhookAssetShots_Errors? = null,
)
