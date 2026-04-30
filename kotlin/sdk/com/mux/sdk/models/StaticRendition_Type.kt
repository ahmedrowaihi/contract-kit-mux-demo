package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class StaticRendition_Type(
    public val raw: String,
) {
    @SerialName("standard") STANDARD("standard"),
    @SerialName("advanced") ADVANCED("advanced"),
}
