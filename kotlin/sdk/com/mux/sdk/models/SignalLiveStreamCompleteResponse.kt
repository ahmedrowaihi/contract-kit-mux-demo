package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class SignalLiveStreamCompleteResponse(
    public val data: Map<String, Any>,
)
