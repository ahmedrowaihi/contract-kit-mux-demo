package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class ListExportsResponse(
    public val data: List<String>,
    @SerialName("total_row_count") public val totalRowCount: Long,
    public val timeframe: List<Long>,
)
