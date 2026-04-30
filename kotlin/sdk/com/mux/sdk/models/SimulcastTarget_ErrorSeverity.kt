package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class SimulcastTarget_ErrorSeverity(
    public val raw: String,
) {
    @SerialName("normal") NORMAL("normal"),
    @SerialName("fatal") FATAL("fatal"),
}
