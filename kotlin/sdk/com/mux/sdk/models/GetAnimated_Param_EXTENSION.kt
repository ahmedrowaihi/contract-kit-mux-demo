package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class GetAnimated_Param_EXTENSION(
    public val raw: String,
) {
    @SerialName("gif") GIF("gif"),
    @SerialName("webp") WEBP("webp"),
}
