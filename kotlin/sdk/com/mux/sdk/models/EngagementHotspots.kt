package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class EngagementHotspots(
    public val hotspots: List<Hotspot>,
    @SerialName("total_views") public val totalViews: Long,
)
