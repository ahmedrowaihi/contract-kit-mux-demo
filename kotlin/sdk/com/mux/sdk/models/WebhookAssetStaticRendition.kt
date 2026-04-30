package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookAssetStaticRendition(
    public val name: WebhookAssetStaticRendition_Name? = null,
    public val ext: WebhookAssetStaticRendition_Ext? = null,
    public val height: Int? = null,
    public val width: Int? = null,
    public val bitrate: Long? = null,
    public val filesize: String? = null,
    public val type: WebhookAssetStaticRendition_Type? = null,
    public val status: WebhookAssetStaticRendition_Status? = null,
    @SerialName("resolution_tier") public val resolutionTier: WebhookAssetStaticRendition_ResolutionTier? = null,
    public val resolution: WebhookAssetStaticRendition_Resolution? = null,
    public val id: String? = null,
    public val passthrough: String? = null,
    @SerialName("asset_id") public val assetId: String? = null,
    public val error: WebhookAssetStaticRendition_Error? = null,
)
