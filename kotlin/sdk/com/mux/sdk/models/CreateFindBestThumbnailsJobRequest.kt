package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class CreateFindBestThumbnailsJobRequest(
    public val passthrough: String? = null,
    public val parameters: FindBestThumbnailsJobParameters,
)
