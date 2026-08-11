package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class OverallValues(
    public val value: Double,
    @SerialName("total_watch_time") public val totalWatchTime: Long,
    @SerialName("total_views") public val totalViews: Long,
    @SerialName("total_playing_time") public val totalPlayingTime: Long,
    @SerialName("global_value") public val globalValue: Double? = null,
)
