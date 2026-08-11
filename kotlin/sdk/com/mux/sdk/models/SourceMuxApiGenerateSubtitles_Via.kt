package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class SourceMuxApiGenerateSubtitles_Via(
    public val raw: String,
) {
    @SerialName("mux_api") MUX_API("mux_api"),
}
