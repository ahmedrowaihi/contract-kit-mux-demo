package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class Hotspot(
    @SerialName("start_ms") public val startMs: Long,
    @SerialName("end_ms") public val endMs: Long,
    public val score: Double,
)
