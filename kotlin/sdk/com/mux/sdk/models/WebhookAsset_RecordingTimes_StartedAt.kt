package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class WebhookAsset_RecordingTimes_StartedAt(
    public val nanos: Int? = null,
    public val seconds: Int,
)
