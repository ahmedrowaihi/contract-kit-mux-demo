package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class CreatePlaybackIDResponse(
    public val data: PlaybackID,
)
