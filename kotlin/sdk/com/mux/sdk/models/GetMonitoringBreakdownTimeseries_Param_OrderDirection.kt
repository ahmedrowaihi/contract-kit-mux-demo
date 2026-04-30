package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class GetMonitoringBreakdownTimeseries_Param_OrderDirection(
    public val raw: String,
) {
    @SerialName("asc") ASC("asc"),
    @SerialName("desc") DESC("desc"),
}
