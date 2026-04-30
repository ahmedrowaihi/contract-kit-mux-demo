package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class WebhookLiveStream_ActiveIngestProtocol(
    public val raw: String,
) {
    @SerialName("rtmp") RTMP("rtmp"),
    @SerialName("srt") SRT("srt"),
}
