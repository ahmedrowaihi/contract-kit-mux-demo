package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class FindScenesTitleStyle(
    public val raw: String,
) {
    @SerialName("descriptive") DESCRIPTIVE("descriptive"),
    @SerialName("editorial") EDITORIAL("editorial"),
    @SerialName("search_optimized") SEARCH_OPTIMIZED("search_optimized"),
    @SerialName("accessibility") ACCESSIBILITY("accessibility"),
}
