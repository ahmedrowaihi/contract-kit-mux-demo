package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class VideoViewResponse(
    public val data: VideoView,
    public val timeframe: List<Long>,
    @SerialName("total_row_count") public val totalRowCount: Long,
)
