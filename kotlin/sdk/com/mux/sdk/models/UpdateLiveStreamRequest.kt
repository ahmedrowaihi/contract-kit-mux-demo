package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class UpdateLiveStreamRequest(
    public val passthrough: String? = null,
    @SerialName("latency_mode") public val latencyMode: UpdateLiveStreamRequest_LatencyMode? = null,
    @SerialName("reconnect_window") public val reconnectWindow: Float? = null,
    @SerialName("use_slate_for_standard_latency") public val useSlateForStandardLatency: Boolean? = null,
    @SerialName("reconnect_slate_url") public val reconnectSlateUrl: String? = null,
    @SerialName("max_continuous_duration") public val maxContinuousDuration: MaxContinuousDuration? = null,
    @SerialName("new_asset_settings") public val newAssetSettings: UpdateLiveStreamNewAssetSettings? = null,
    public val meta: LiveStreamMetadata? = null,
)
