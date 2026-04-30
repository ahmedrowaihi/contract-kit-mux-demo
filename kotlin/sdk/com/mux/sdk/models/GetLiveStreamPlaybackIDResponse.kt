package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class GetLiveStreamPlaybackIDResponse(
    public val data: PlaybackID,
)
