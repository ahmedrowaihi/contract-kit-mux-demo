package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class DirectiveRunListResponse(
    public val data: List<DirectiveRunDetail>,
    @SerialName("total_row_count") public val totalRowCount: Int,
)
