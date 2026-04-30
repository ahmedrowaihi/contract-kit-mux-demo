package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class ListAnnotationsResponse(
    public val data: List<Annotation>,
    @SerialName("total_row_count") public val totalRowCount: Int,
    public val timeframe: List<Any>? = null,
)
