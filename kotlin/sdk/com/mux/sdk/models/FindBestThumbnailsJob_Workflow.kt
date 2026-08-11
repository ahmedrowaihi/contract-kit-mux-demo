package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class FindBestThumbnailsJob_Workflow(
    public val raw: String,
) {
    @SerialName("find-best-thumbnails") FIND_BEST_THUMBNAILS("find-best-thumbnails"),
}
