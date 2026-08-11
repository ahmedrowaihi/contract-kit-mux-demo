package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class FindBestThumbnailsJobOutputs_BestThumbnails_Subscores(
    public val focus: Double,
    @SerialName("face_or_action") public val faceOrAction: Double,
    public val composition: Double,
    @SerialName("contrast_color") public val contrastColor: Double,
    @SerialName("brand_fit") public val brandFit: Double,
)
