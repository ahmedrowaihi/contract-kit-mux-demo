package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class WebhookFindKeyMomentsJob_Outputs(
    public val moments: List<WebhookFindKeyMomentsJob_Outputs_Moments>,
)
