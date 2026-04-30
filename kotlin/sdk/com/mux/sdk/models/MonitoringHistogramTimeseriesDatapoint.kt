package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class MonitoringHistogramTimeseriesDatapoint(
    public val timestamp: String,
    public val sum: Long,
    public val p95: Double,
    public val median: Double,
    @SerialName("max_percentage") public val maxPercentage: Double,
    @SerialName("bucket_values") public val bucketValues: List<MonitoringHistogramTimeseriesBucketValues>,
    public val average: Double,
)
