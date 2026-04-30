package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class GenerateTrackSubtitlesRequest(
    @SerialName("generated_subtitles") public val generatedSubtitles: List<AssetGeneratedSubtitleSettings>,
)
