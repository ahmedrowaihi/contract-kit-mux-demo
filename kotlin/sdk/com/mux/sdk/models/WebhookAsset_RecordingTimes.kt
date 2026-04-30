package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookAsset_RecordingTimes(
    @SerialName("started_at") public val startedAt: WebhookAsset_RecordingTimes_StartedAt? = null,
    public val duration: Double? = null,
    public val type: WebhookAsset_RecordingTimes_Type? = null,
)
