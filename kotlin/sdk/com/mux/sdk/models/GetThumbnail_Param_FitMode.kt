package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class GetThumbnail_Param_FitMode(
    public val raw: String,
) {
    @SerialName("preserve") PRESERVE("preserve"),
    @SerialName("stretch") STRETCH("stretch"),
    @SerialName("crop") CROP("crop"),
    @SerialName("smartcrop") SMARTCROP("smartcrop"),
    @SerialName("pad") PAD("pad"),
}
