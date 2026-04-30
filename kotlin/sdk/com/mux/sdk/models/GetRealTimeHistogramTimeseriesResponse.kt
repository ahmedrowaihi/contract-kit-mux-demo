package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class GetRealTimeHistogramTimeseriesResponse(
    public val meta: GetRealTimeHistogramTimeseriesResponse_Meta,
    public val data: List<RealTimeHistogramTimeseriesDatapoint>,
    @SerialName("total_row_count") public val totalRowCount: Long,
    public val timeframe: List<Long>,
)
