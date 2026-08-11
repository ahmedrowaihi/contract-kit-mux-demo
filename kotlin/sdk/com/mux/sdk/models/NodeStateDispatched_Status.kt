package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class NodeStateDispatched_Status(
    public val raw: String,
) {
    @SerialName("dispatched") DISPATCHED("dispatched"),
}
