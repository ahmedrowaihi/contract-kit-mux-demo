package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class WebhookAsset_IngestType(
    public val raw: String,
) {
    @SerialName("on_demand_url") ON_DEMAND_URL("on_demand_url"),
    @SerialName("on_demand_direct_upload") ON_DEMAND_DIRECT_UPLOAD("on_demand_direct_upload"),
    @SerialName("on_demand_clip") ON_DEMAND_CLIP("on_demand_clip"),
    @SerialName("live_rtmp") LIVE_RTMP("live_rtmp"),
    @SerialName("live_srt") LIVE_SRT("live_srt"),
}
