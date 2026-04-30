package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookAsset_StaticRenditions_Files(
    public val name: WebhookAsset_StaticRenditions_Files_Name? = null,
    public val ext: WebhookAsset_StaticRenditions_Files_Ext? = null,
    public val height: Int? = null,
    public val width: Int? = null,
    public val bitrate: Long? = null,
    public val filesize: Long? = null,
    public val type: WebhookAsset_StaticRenditions_Files_Type? = null,
    public val status: WebhookAsset_StaticRenditions_Files_Status? = null,
    @SerialName("resolution_tier") public val resolutionTier: WebhookAsset_StaticRenditions_Files_ResolutionTier? = null,
    public val resolution: WebhookAsset_StaticRenditions_Files_Resolution? = null,
    public val id: String? = null,
    public val passthrough: String? = null,
)
