package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class WebhookModerateJob_Outputs_MaxScores(
    public val sexual: Double,
    public val violence: Double,
)
