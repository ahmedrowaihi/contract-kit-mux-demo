package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class CreateSimulcastTargetRequest(
    public val passthrough: String? = null,
    @SerialName("stream_key") public val streamKey: String? = null,
    public val url: String,
)
