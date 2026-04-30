package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class MonitoringBreakdownTimeseriesValues(
    public val values: List<MonitoringBreakdownTimeseriesDatapoint>,
    public val date: String,
)
