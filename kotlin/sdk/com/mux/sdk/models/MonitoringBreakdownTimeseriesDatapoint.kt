package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class MonitoringBreakdownTimeseriesDatapoint(
    public val value: String,
    @SerialName("metric_value") public val metricValue: Double,
    @SerialName("concurrent_viewers") public val concurrentViewers: Long,
    @SerialName("starting_up_viewers") public val startingUpViewers: Long,
)
