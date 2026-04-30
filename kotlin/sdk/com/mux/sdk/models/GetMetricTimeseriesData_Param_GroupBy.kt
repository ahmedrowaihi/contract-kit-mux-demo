package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class GetMetricTimeseriesData_Param_GroupBy(
    public val raw: String,
) {
    @SerialName("minute") MINUTE("minute"),
    @SerialName("ten_minutes") TEN_MINUTES("ten_minutes"),
    @SerialName("hour") HOUR("hour"),
    @SerialName("day") DAY("day"),
}
