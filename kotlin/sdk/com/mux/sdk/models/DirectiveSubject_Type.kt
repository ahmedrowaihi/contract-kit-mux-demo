package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class DirectiveSubject_Type(
    public val raw: String,
) {
    @SerialName("video.asset") VIDEO_ASSET("video.asset"),
    @SerialName("video.live_stream") VIDEO_LIVE_STREAM("video.live_stream"),
}
