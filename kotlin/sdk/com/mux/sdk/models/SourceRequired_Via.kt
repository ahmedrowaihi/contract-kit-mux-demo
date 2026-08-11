package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class SourceRequired_Via(
    public val raw: String,
) {
    @SerialName("required") REQUIRED("required"),
}
