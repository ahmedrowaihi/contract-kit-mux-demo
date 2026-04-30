package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class GetMonitoringHistogramTimeseries_Param_MONITORINGHISTOGRAMMETRICID(
    public val raw: String,
) {
    @SerialName("video-startup-time") VIDEO_STARTUP_TIME("video-startup-time"),
}
