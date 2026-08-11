package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class DirectiveRun_Status(
    public val raw: String,
) {
    @SerialName("pending") PENDING("pending"),
}
