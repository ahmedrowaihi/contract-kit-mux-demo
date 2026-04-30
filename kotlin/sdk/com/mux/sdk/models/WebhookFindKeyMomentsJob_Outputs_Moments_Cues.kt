package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookFindKeyMomentsJob_Outputs_Moments_Cues(
    @SerialName("start_ms") public val startMs: Double,
    @SerialName("end_ms") public val endMs: Double,
    public val text: String,
)
