package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class FindBestThumbnailsJobOutputs_BestThumbnails(
    @SerialName("timestamp_ms") public val timestampMs: Int,
    public val subscores: FindBestThumbnailsJobOutputs_BestThumbnails_Subscores,
    public val overall: Double,
    public val description: String,
    @SerialName("alt_text") public val altText: String? = null,
)
