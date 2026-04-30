package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class GetMonitoringBreakdownTimeseries_Param_OrderBy(
    public val raw: String,
) {
    @SerialName("negative_impact") NEGATIVE_IMPACT("negative_impact"),
    @SerialName("value") VALUE("value"),
    @SerialName("views") VIEWS("views"),
    @SerialName("field") FIELD("field"),
}
