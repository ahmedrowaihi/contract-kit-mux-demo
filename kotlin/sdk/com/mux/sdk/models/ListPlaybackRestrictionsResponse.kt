package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class ListPlaybackRestrictionsResponse(
    public val data: List<PlaybackRestriction>,
)
