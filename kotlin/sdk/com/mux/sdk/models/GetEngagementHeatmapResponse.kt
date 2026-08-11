package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class GetEngagementHeatmapResponse(
    public val data: EngagementHeatmap,
    @SerialName("total_row_count") public val totalRowCount: Long,
    public val timeframe: List<Long>,
)
