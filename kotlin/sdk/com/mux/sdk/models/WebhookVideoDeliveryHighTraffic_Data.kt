package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookVideoDeliveryHighTraffic_Data(
    @SerialName("live_stream_id") public val liveStreamId: String? = null,
    @SerialName("asset_id") public val assetId: String,
    public val passthrough: String? = null,
    @SerialName("created_at") public val createdAt: Int,
    @SerialName("deleted_at") public val deletedAt: Int? = null,
    @SerialName("asset_state") public val assetState: WebhookVideoDeliveryHighTraffic_Data_AssetState,
    @SerialName("asset_duration") public val assetDuration: Double,
    @SerialName("asset_resolution_tier") public val assetResolutionTier: WebhookVideoDeliveryHighTraffic_Data_AssetResolutionTier,
    @SerialName("asset_encoding_tier") public val assetEncodingTier: WebhookVideoDeliveryHighTraffic_Data_AssetEncodingTier,
    @SerialName("asset_video_quality") public val assetVideoQuality: WebhookVideoDeliveryHighTraffic_Data_AssetVideoQuality? = null,
    @SerialName("delivered_seconds") public val deliveredSeconds: Double,
    @SerialName("delivered_seconds_by_resolution") public val deliveredSecondsByResolution: WebhookVideoDeliveryHighTraffic_Data_DeliveredSecondsByResolution,
)
