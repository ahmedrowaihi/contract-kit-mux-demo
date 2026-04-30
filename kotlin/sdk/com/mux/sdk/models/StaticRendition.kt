package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class StaticRendition(
    public val name: StaticRendition_Name? = null,
    public val ext: StaticRendition_Ext? = null,
    public val height: Int? = null,
    public val width: Int? = null,
    public val bitrate: Long? = null,
    public val filesize: String? = null,
    public val type: StaticRendition_Type? = null,
    public val status: StaticRendition_Status? = null,
    @SerialName("resolution_tier") public val resolutionTier: StaticRendition_ResolutionTier? = null,
    public val resolution: StaticRendition_Resolution? = null,
    public val id: String? = null,
    public val passthrough: String? = null,
)
