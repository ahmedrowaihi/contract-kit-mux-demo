package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class FindKeyMomentsJobParameters(
    @SerialName("asset_id") public val assetId: String,
    @SerialName("max_moments") public val maxMoments: Int? = null,
    @SerialName("target_duration_ms") public val targetDurationMs: FindKeyMomentsJobParameters_TargetDurationMs? = null,
    @SerialName("output_steering") public val outputSteering: FindKeyMomentsOutputSteering? = null,
)
