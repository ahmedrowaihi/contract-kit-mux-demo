package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class KeyMomentQuotableSegment(
    @SerialName("start_ms") public val startMs: Double,
    public val text: String,
)
