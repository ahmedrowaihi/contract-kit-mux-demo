package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class FindBestThumbnailsJobParameters(
    @SerialName("asset_id") public val assetId: String,
    @SerialName("max_thumbnails") public val maxThumbnails: Int? = null,
    @SerialName("output_steering") public val outputSteering: FindBestThumbnailsOutputSteering? = null,
)
