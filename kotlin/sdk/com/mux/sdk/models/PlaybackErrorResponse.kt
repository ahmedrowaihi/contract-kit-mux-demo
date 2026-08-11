package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class PlaybackErrorResponse(
    public val error: PlaybackErrorResponse_Error? = null,
    public val code: Int? = null,
    public val message: String? = null,
)
