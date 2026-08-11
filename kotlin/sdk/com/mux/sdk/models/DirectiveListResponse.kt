package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class DirectiveListResponse(
    public val data: List<Directive>,
    @SerialName("total_row_count") public val totalRowCount: Int,
)
