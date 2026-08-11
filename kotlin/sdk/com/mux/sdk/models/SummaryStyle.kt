package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class SummaryStyle(
    public val raw: String,
) {
    @SerialName("concise") CONCISE("concise"),
    @SerialName("detailed") DETAILED("detailed"),
    @SerialName("editorial") EDITORIAL("editorial"),
}
