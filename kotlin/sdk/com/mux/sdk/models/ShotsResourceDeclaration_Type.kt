package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class ShotsResourceDeclaration_Type(
    public val raw: String,
) {
    @SerialName("video.asset.shots") VIDEO_ASSET_SHOTS("video.asset.shots"),
}
