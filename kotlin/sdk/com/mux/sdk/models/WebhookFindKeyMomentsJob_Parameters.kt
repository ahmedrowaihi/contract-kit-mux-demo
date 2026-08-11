package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookFindKeyMomentsJob_Parameters(
    @SerialName("asset_id") public val assetId: String,
    @SerialName("max_moments") public val maxMoments: Int? = null,
    @SerialName("target_duration_ms") public val targetDurationMs: WebhookFindKeyMomentsJob_Parameters_TargetDurationMs? = null,
    @SerialName("output_steering") public val outputSteering: WebhookFindKeyMomentsJob_Parameters_OutputSteering? = null,
)
