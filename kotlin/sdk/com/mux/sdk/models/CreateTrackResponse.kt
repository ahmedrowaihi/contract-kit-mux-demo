package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class CreateTrackResponse(
    public val data: Track,
)
