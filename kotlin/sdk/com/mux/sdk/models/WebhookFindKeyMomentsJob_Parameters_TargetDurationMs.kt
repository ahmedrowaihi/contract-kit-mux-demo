package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class WebhookFindKeyMomentsJob_Parameters_TargetDurationMs(
    public val min: Int,
    public val max: Int,
)
