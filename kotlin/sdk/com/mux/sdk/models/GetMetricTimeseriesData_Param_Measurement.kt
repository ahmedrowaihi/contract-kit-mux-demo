package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class GetMetricTimeseriesData_Param_Measurement(
    public val raw: String,
) {
    @SerialName("95th") _95TH("95th"),
    @SerialName("median") MEDIAN("median"),
    @SerialName("avg") AVG("avg"),
    @SerialName("count") COUNT("count"),
    @SerialName("sum") SUM("sum"),
}
