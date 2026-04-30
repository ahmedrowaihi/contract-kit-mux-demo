package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class GetMonitoringBreakdownTimeseriesResponse(
    public val data: List<MonitoringBreakdownTimeseriesValues>,
    @SerialName("total_row_count") public val totalRowCount: Long,
    public val timeframe: List<Long>,
)
