package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class UpdateLiveStreamRequest_LatencyMode(
    public val raw: String,
) {
    @SerialName("low") LOW("low"),
    @SerialName("reduced") REDUCED("reduced"),
    @SerialName("standard") STANDARD("standard"),
}
