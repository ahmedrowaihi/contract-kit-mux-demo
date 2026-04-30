package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class WebhookAsset_StaticRenditions_Files_Name(
    public val raw: String,
) {
    @SerialName("low.mp4") LOW_MP4("low.mp4"),
    @SerialName("medium.mp4") MEDIUM_MP4("medium.mp4"),
    @SerialName("high.mp4") HIGH_MP4("high.mp4"),
    @SerialName("highest.mp4") HIGHEST_MP4("highest.mp4"),
    @SerialName("audio.m4a") AUDIO_M4A("audio.m4a"),
    @SerialName("capped-1080p.mp4") CAPPED_1080P_MP4("capped-1080p.mp4"),
    @SerialName("2160p.mp4") _2160P_MP4("2160p.mp4"),
    @SerialName("1440p.mp4") _1440P_MP4("1440p.mp4"),
    @SerialName("1080p.mp4") _1080P_MP4("1080p.mp4"),
    @SerialName("720p.mp4") _720P_MP4("720p.mp4"),
    @SerialName("540p.mp4") _540P_MP4("540p.mp4"),
    @SerialName("480p.mp4") _480P_MP4("480p.mp4"),
    @SerialName("360p.mp4") _360P_MP4("360p.mp4"),
    @SerialName("270p.mp4") _270P_MP4("270p.mp4"),
}
