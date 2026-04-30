package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class GetMetricTimeseriesDataResponse_Meta(
    public val granularity: String? = null,
    public val aggregation: String? = null,
)
