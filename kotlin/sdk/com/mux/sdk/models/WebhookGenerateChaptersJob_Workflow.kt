package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class WebhookGenerateChaptersJob_Workflow(
    public val raw: String,
) {
    @SerialName("generate-chapters") GENERATE_CHAPTERS("generate-chapters"),
}
