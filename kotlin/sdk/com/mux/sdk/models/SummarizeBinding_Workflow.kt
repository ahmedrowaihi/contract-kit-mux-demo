package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class SummarizeBinding_Workflow(
    public val raw: String,
) {
    @SerialName("summarize") SUMMARIZE("summarize"),
}
