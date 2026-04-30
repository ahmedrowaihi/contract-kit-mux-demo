package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class StaticRendition_Status(
    public val raw: String,
) {
    @SerialName("ready") READY("ready"),
    @SerialName("preparing") PREPARING("preparing"),
    @SerialName("skipped") SKIPPED("skipped"),
    @SerialName("errored") ERRORED("errored"),
}
