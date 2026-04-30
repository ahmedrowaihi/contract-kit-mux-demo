package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class DeliveryReport(
    @SerialName("live_stream_id") public val liveStreamId: String? = null,
    @SerialName("asset_id") public val assetId: String,
    public val passthrough: String? = null,
    @SerialName("created_at") public val createdAt: String,
    @SerialName("deleted_at") public val deletedAt: String? = null,
    @SerialName("asset_state") public val assetState: DeliveryReport_AssetState,
    @SerialName("asset_duration") public val assetDuration: Double,
    @SerialName("asset_resolution_tier") public val assetResolutionTier: DeliveryReport_AssetResolutionTier,
    @SerialName("asset_encoding_tier") public val assetEncodingTier: DeliveryReport_AssetEncodingTier,
    @SerialName("asset_video_quality") public val assetVideoQuality: DeliveryReport_AssetVideoQuality? = null,
    @SerialName("delivered_seconds") public val deliveredSeconds: Double,
    @SerialName("delivered_seconds_by_resolution") public val deliveredSecondsByResolution: DeliveryReport_DeliveredSecondsByResolution,
)
