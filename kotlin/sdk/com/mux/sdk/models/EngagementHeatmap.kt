package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class EngagementHeatmap(
    public val value: List<Double>,
    @SerialName("total_views") public val totalViews: Long,
)
