package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class WebhookFindKeyMomentsJob_Parameters_OutputSteering_TitleStyle(
    public val raw: String,
) {
    @SerialName("descriptive") DESCRIPTIVE("descriptive"),
    @SerialName("punchy") PUNCHY("punchy"),
    @SerialName("educational") EDUCATIONAL("educational"),
    @SerialName("social") SOCIAL("social"),
}
