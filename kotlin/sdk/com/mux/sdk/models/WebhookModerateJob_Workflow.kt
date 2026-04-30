package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class WebhookModerateJob_Workflow(
    public val raw: String,
) {
    @SerialName("moderate") MODERATE("moderate"),
}
