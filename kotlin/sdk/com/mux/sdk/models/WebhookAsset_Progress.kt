package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class WebhookAsset_Progress(
    public val state: WebhookAsset_Progress_State,
    public val progress: Double,
)
