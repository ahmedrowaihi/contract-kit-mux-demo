package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class SourceMuxApiCreateTrackParams_Type(
    public val raw: String,
) {
    @SerialName("text") TEXT("text"),
    @SerialName("audio") AUDIO("audio"),
}
