package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class GetHlsManifest_Param_MinResolution(
    public val raw: String,
) {
    @SerialName("270p") _270P("270p"),
    @SerialName("360p") _360P("360p"),
    @SerialName("480p") _480P("480p"),
    @SerialName("540p") _540P("540p"),
    @SerialName("720p") _720P("720p"),
    @SerialName("1080p") _1080P("1080p"),
    @SerialName("1440p") _1440P("1440p"),
    @SerialName("2160p") _2160P("2160p"),
}
