package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class WebhookLiveStream_SimulcastTargets_ErrorSeverity(
    public val raw: String,
) {
    @SerialName("normal") NORMAL("normal"),
    @SerialName("fatal") FATAL("fatal"),
}
