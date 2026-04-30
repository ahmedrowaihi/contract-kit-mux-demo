package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class WebhookGenerateChaptersJob_Outputs(
    public val chapters: List<WebhookGenerateChaptersJob_Outputs_Chapters>,
)
