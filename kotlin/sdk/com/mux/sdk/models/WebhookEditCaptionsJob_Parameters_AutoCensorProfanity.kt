package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookEditCaptionsJob_Parameters_AutoCensorProfanity(
    @SerialName("detection_method") public val detectionMethod: WebhookEditCaptionsJob_Parameters_AutoCensorProfanity_DetectionMethod? = null,
    public val mode: WebhookEditCaptionsJob_Parameters_AutoCensorProfanity_Mode? = null,
    @SerialName("always_censor") public val alwaysCensor: List<String>? = null,
    @SerialName("never_censor") public val neverCensor: List<String>? = null,
)
