package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class NodeStateFailed_Status(
    public val raw: String,
) {
    @SerialName("failed") FAILED("failed"),
}
