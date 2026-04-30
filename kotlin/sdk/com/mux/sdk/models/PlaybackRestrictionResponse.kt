package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class PlaybackRestrictionResponse(
    public val data: PlaybackRestriction,
)
