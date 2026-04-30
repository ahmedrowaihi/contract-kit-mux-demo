package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class GetMonitoringHistogramTimeseriesResponse(
    public val meta: GetMonitoringHistogramTimeseriesResponse_Meta,
    public val data: List<MonitoringHistogramTimeseriesDatapoint>,
    @SerialName("total_row_count") public val totalRowCount: Long,
    public val timeframe: List<Long>,
)
