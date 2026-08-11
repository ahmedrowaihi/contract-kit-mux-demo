package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class ChapterGranularity(
    public val raw: String,
) {
    @SerialName("coarse") COARSE("coarse"),
    @SerialName("balanced") BALANCED("balanced"),
    @SerialName("fine") FINE("fine"),
}
