package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class TrackResourceDeclaration_Type(
    public val raw: String,
) {
    @SerialName("video.asset.track") VIDEO_ASSET_TRACK("video.asset.track"),
}
