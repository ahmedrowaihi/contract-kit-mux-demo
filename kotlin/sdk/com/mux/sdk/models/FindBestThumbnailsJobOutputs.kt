package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class FindBestThumbnailsJobOutputs(
    @SerialName("best_thumbnails") public val bestThumbnails: List<FindBestThumbnailsJobOutputs_BestThumbnails>,
)
