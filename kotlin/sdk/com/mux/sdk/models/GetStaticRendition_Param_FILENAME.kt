package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class GetStaticRendition_Param_FILENAME(
    public val raw: String,
) {
    @SerialName("capped-1080p.mp4") CAPPED_1080P_MP4("capped-1080p.mp4"),
    @SerialName("audio.m4a") AUDIO_M4A("audio.m4a"),
    @SerialName("low.mp4") LOW_MP4("low.mp4"),
    @SerialName("medium.mp4") MEDIUM_MP4("medium.mp4"),
    @SerialName("high.mp4") HIGH_MP4("high.mp4"),
}
