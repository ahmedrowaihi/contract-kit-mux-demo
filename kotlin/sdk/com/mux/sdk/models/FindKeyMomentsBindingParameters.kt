package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class FindKeyMomentsBindingParameters(
    @SerialName("max_moments") public val maxMoments: Int? = null,
    @SerialName("target_duration_ms") public val targetDurationMs: FindKeyMomentsBindingParameters_TargetDurationMs? = null,
    @SerialName("output_steering") public val outputSteering: FindKeyMomentsOutputSteering? = null,
)
