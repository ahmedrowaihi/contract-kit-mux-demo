package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class PlaybackErrorResponse_Error(
    public val message: String,
    public val messages: List<String>? = null,
    public val type: String? = null,
    public val code: Int? = null,
)
