package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class GetMonitoringBreakdownTimeseries_Param_MONITORINGMETRICID(
    public val raw: String,
) {
    @SerialName("current-concurrent-viewers") CURRENT_CONCURRENT_VIEWERS("current-concurrent-viewers"),
    @SerialName("current-rebuffering-percentage") CURRENT_REBUFFERING_PERCENTAGE("current-rebuffering-percentage"),
    @SerialName("exits-before-video-start") EXITS_BEFORE_VIDEO_START("exits-before-video-start"),
    @SerialName("playback-failure-percentage") PLAYBACK_FAILURE_PERCENTAGE("playback-failure-percentage"),
    @SerialName("current-average-bitrate") CURRENT_AVERAGE_BITRATE("current-average-bitrate"),
    @SerialName("video-startup-failure-percentage") VIDEO_STARTUP_FAILURE_PERCENTAGE("video-startup-failure-percentage"),
}
