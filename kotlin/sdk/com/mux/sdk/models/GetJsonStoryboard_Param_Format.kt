package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class GetJsonStoryboard_Param_Format(
    public val raw: String,
) {
    @SerialName("jpg") JPG("jpg"),
    @SerialName("png") PNG("png"),
    @SerialName("webp") WEBP("webp"),
}
