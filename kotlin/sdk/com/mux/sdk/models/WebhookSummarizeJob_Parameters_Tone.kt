package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class WebhookSummarizeJob_Parameters_Tone(
    public val raw: String,
) {
    @SerialName("neutral") NEUTRAL("neutral"),
    @SerialName("playful") PLAYFUL("playful"),
    @SerialName("professional") PROFESSIONAL("professional"),
}
