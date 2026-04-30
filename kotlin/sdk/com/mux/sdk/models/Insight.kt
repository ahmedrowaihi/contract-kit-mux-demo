package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class Insight(
    @SerialName("total_watch_time") public val totalWatchTime: Long,
    @SerialName("total_playing_time") public val totalPlayingTime: Long,
    @SerialName("total_views") public val totalViews: Long,
    @SerialName("negative_impact_score") public val negativeImpactScore: Float,
    public val metric: Double,
    @SerialName("filter_value") public val filterValue: String,
    @SerialName("filter_column") public val filterColumn: String,
)
