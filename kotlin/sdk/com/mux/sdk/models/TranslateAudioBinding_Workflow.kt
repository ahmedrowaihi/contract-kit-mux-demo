package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class TranslateAudioBinding_Workflow(
    public val raw: String,
) {
    @SerialName("translate-audio") TRANSLATE_AUDIO("translate-audio"),
}
