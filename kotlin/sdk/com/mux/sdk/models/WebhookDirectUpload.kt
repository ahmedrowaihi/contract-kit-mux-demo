package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookDirectUpload(
    public val id: String,
    public val timeout: Int,
    public val status: WebhookDirectUpload_Status,
    @SerialName("new_asset_settings") public val newAssetSettings: WebhookDirectUpload_NewAssetSettings? = null,
    @SerialName("asset_id") public val assetId: String? = null,
    @SerialName("cors_origin") public val corsOrigin: String,
    public val url: String? = null,
    public val test: Boolean? = null,
)
