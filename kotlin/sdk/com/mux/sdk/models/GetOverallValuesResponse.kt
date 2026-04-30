package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class GetOverallValuesResponse(
    public val data: OverallValues,
    @SerialName("total_row_count") public val totalRowCount: Long,
    public val timeframe: List<Long>,
    public val meta: GetOverallValuesResponse_Meta,
)
