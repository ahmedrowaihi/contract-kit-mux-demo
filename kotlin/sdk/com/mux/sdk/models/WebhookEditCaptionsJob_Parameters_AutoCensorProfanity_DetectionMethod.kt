package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class WebhookEditCaptionsJob_Parameters_AutoCensorProfanity_DetectionMethod(
    public val raw: String,
) {
    @SerialName("llm") LLM("llm"),
}
