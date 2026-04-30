package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookVideoDeliveryHighTraffic_Data_DeliveredSecondsByResolution(
    @SerialName("tier_2160p") public val tier2160p: Double? = null,
    @SerialName("tier_1440p") public val tier1440p: Double? = null,
    @SerialName("tier_1080p") public val tier1080p: Double? = null,
    @SerialName("tier_720p") public val tier720p: Double? = null,
    @SerialName("tier_audio_only") public val tierAudioOnly: Double? = null,
)
