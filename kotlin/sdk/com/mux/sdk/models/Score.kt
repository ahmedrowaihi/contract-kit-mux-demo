package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class Score(
    @SerialName("watch_time") public val watchTime: Long? = null,
    @SerialName("view_count") public val viewCount: Long? = null,
    @SerialName("unique_viewers") public val uniqueViewers: Long? = null,
    @SerialName("started_views") public val startedViews: Long? = null,
    @SerialName("total_playing_time") public val totalPlayingTime: Long? = null,
    public val name: String,
    @SerialName("ended_views") public val endedViews: Long? = null,
    public val value: Double? = null,
    public val type: String? = null,
    public val metric: String? = null,
    public val items: List<Metric>? = null,
)
