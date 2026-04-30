package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class VideoViewEvent(
    @SerialName("viewer_time") public val viewerTime: Long,
    @SerialName("playback_time") public val playbackTime: Long,
    public val name: String,
    @SerialName("event_time") public val eventTime: Long,
    public val details: Map<String, Any>,
)
