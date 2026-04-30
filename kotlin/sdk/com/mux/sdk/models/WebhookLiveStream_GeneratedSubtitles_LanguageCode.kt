package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class WebhookLiveStream_GeneratedSubtitles_LanguageCode(
    public val raw: String,
) {
    @SerialName("en") EN("en"),
    @SerialName("en-US") EN_US("en-US"),
    @SerialName("es") ES("es"),
    @SerialName("fr") FR("fr"),
    @SerialName("de") DE("de"),
    @SerialName("pt") PT("pt"),
    @SerialName("it") IT("it"),
}
