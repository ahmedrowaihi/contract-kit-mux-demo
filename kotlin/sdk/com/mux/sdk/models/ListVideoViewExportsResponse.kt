package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class ListVideoViewExportsResponse(
    public val data: List<ExportDate>,
    @SerialName("total_row_count") public val totalRowCount: Int,
    public val timeframe: List<Int>,
)
