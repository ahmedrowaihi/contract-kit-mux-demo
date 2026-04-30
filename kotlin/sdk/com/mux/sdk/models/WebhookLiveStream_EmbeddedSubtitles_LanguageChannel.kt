package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class WebhookLiveStream_EmbeddedSubtitles_LanguageChannel(
    public val raw: String,
) {
    @SerialName("cc1") CC1("cc1"),
    @SerialName("cc2") CC2("cc2"),
    @SerialName("cc3") CC3("cc3"),
    @SerialName("cc4") CC4("cc4"),
}
