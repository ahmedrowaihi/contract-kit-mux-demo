package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class WebhookGenerateChaptersJob_Parameters_OutputSteering_ChapterStyle(
    public val raw: String,
) {
    @SerialName("descriptive") DESCRIPTIVE("descriptive"),
    @SerialName("punchy") PUNCHY("punchy"),
    @SerialName("educational") EDUCATIONAL("educational"),
    @SerialName("seo") SEO("seo"),
    @SerialName("platform_neutral") PLATFORM_NEUTRAL("platform_neutral"),
}
