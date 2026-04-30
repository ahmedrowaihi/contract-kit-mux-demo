package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class UpdateLiveStreamEmbeddedSubtitlesRequest(
    @SerialName("embedded_subtitles") public val embeddedSubtitles: List<LiveStreamEmbeddedSubtitleRequest>? = null,
)
