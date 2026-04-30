package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class GenerateTrackSubtitlesResponse(
    public val data: List<Track>,
)
