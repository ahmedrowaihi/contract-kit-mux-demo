package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class GetImageStoryboard_Param_EXTENSION(
    public val raw: String,
) {
    @SerialName("jpg") JPG("jpg"),
    @SerialName("png") PNG("png"),
    @SerialName("webp") WEBP("webp"),
}
