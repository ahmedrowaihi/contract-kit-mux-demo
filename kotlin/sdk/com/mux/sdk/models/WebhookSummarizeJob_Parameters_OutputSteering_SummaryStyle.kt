package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class WebhookSummarizeJob_Parameters_OutputSteering_SummaryStyle(
    public val raw: String,
) {
    @SerialName("concise") CONCISE("concise"),
    @SerialName("detailed") DETAILED("detailed"),
    @SerialName("editorial") EDITORIAL("editorial"),
}
