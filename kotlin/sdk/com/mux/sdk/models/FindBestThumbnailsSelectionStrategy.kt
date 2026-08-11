package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class FindBestThumbnailsSelectionStrategy(
    public val raw: String,
) {
    @SerialName("face_or_action") FACE_OR_ACTION("face_or_action"),
    @SerialName("clean_composition") CLEAN_COMPOSITION("clean_composition"),
    @SerialName("high_contrast") HIGH_CONTRAST("high_contrast"),
    @SerialName("brand_safe") BRAND_SAFE("brand_safe"),
    @SerialName("campaign_thumbnail") CAMPAIGN_THUMBNAIL("campaign_thumbnail"),
}
