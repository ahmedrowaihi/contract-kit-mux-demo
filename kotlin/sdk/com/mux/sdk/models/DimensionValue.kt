package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class DimensionValue(
    public val value: String,
    @SerialName("total_count") public val totalCount: Long,
)
