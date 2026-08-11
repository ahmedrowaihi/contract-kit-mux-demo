package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class KeyMomentsTitleStyle(
    public val raw: String,
) {
    @SerialName("descriptive") DESCRIPTIVE("descriptive"),
    @SerialName("punchy") PUNCHY("punchy"),
    @SerialName("educational") EDUCATIONAL("educational"),
    @SerialName("social") SOCIAL("social"),
}
