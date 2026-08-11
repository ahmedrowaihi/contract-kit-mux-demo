package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class FindScenesNarrationDetail(
    public val raw: String,
) {
    @SerialName("concise") CONCISE("concise"),
    @SerialName("balanced") BALANCED("balanced"),
    @SerialName("detailed") DETAILED("detailed"),
}
