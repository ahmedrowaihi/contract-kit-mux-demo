package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookGenerateChaptersJob_Outputs_Chapters(
    @SerialName("start_time") public val startTime: Double,
    public val title: String,
)
