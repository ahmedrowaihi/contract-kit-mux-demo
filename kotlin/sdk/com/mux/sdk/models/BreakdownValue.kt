package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class BreakdownValue(
    public val views: Long,
    public val value: Double,
    @SerialName("total_watch_time") public val totalWatchTime: Long,
    @SerialName("total_playing_time") public val totalPlayingTime: Long,
    @SerialName("negative_impact") public val negativeImpact: Int,
    public val field: String,
)
