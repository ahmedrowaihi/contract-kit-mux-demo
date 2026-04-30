package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class GetMonitoringBreakdownTimeseries_Param_Dimension(
    public val raw: String,
) {
    @SerialName("asn") ASN("asn"),
    @SerialName("cdn") CDN("cdn"),
    @SerialName("country") COUNTRY("country"),
    @SerialName("operating_system") OPERATING_SYSTEM("operating_system"),
    @SerialName("player_name") PLAYER_NAME("player_name"),
    @SerialName("region") REGION("region"),
    @SerialName("stream_type") STREAM_TYPE("stream_type"),
    @SerialName("sub_property_id") SUB_PROPERTY_ID("sub_property_id"),
    @SerialName("video_series") VIDEO_SERIES("video_series"),
    @SerialName("video_title") VIDEO_TITLE("video_title"),
    @SerialName("view_has_ad") VIEW_HAS_AD("view_has_ad"),
}
