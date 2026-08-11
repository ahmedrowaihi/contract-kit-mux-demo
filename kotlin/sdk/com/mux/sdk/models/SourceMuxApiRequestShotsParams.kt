package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class SourceMuxApiRequestShotsParams(
    @SerialName("image_source") public val imageSource: SourceMuxApiRequestShotsParams_ImageSource? = null,
)
