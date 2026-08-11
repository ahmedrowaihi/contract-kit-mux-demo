package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class SourceMuxApiRequestShots_Action(
    public val raw: String,
) {
    @SerialName("request_shots") REQUEST_SHOTS("request_shots"),
}
