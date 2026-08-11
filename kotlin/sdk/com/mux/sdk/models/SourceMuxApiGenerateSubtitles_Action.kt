package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class SourceMuxApiGenerateSubtitles_Action(
    public val raw: String,
) {
    @SerialName("generate_subtitles") GENERATE_SUBTITLES("generate_subtitles"),
}
