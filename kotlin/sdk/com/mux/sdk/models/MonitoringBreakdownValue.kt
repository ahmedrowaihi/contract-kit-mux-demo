package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class MonitoringBreakdownValue(
    public val value: String,
    @SerialName("negative_impact") public val negativeImpact: Long,
    @SerialName("metric_value") public val metricValue: Double,
    @SerialName("display_value") public val displayValue: String? = null,
    @SerialName("concurrent_viewers") public val concurrentViewers: Long,
    @SerialName("starting_up_viewers") public val startingUpViewers: Long,
)
