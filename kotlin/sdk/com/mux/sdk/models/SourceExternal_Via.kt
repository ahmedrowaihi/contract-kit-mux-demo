package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class SourceExternal_Via(
    public val raw: String,
) {
    @SerialName("external") EXTERNAL("external"),
}
