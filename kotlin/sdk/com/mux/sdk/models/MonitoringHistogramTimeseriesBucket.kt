package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class MonitoringHistogramTimeseriesBucket(
    public val start: Long,
    public val end: Long,
)
