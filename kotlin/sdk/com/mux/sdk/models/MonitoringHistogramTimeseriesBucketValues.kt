package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class MonitoringHistogramTimeseriesBucketValues(
    public val percentage: Double,
    public val count: Long,
)
