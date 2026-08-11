package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class FindBestThumbnailsScoringPriority(
    public val raw: String,
) {
    @SerialName("focus") FOCUS("focus"),
    @SerialName("face_or_action") FACE_OR_ACTION("face_or_action"),
    @SerialName("composition") COMPOSITION("composition"),
    @SerialName("contrast_color") CONTRAST_COLOR("contrast_color"),
    @SerialName("brand_fit") BRAND_FIT("brand_fit"),
}
