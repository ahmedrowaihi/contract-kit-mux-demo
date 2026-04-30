package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class MonitoringTimeseriesDatapoint(
    public val value: Double,
    public val date: String,
    @SerialName("concurrent_viewers") public val concurrentViewers: Long,
)
