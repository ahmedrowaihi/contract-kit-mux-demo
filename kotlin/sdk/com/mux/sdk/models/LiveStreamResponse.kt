package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class LiveStreamResponse(
    public val data: LiveStream,
)
