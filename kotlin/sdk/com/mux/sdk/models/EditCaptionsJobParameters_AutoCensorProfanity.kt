package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class EditCaptionsJobParameters_AutoCensorProfanity(
    @SerialName("detection_method") public val detectionMethod: EditCaptionsJobParameters_AutoCensorProfanity_DetectionMethod? = null,
    public val mode: EditCaptionsJobParameters_AutoCensorProfanity_Mode? = null,
    @SerialName("always_censor") public val alwaysCensor: List<String>? = null,
    @SerialName("never_censor") public val neverCensor: List<String>? = null,
)
