package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class TrackResourceDeclaration_Kind(
    public val raw: String,
) {
    @SerialName("caption") CAPTION("caption"),
    @SerialName("audio") AUDIO("audio"),
}
