package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class UpdateAssetMP4SupportRequest_Mp4Support(
    public val raw: String,
) {
    @SerialName("standard") STANDARD("standard"),
    @SerialName("none") NONE("none"),
    @SerialName("capped-1080p") CAPPED_1080P("capped-1080p"),
    @SerialName("audio-only") AUDIO_ONLY("audio-only"),
    @SerialName("audio-only,capped-1080p") AUDIO_ONLY_CAPPED_1080P("audio-only,capped-1080p"),
}
