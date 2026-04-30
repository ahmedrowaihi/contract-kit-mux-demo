package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class GetRealTimeHistogramTimeseriesResponse_Meta(
    @SerialName("bucket_unit") public val bucketUnit: String,
    public val buckets: List<RealTimeHistogramTimeseriesBucket>,
)
