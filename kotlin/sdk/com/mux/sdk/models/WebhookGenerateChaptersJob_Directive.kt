package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookGenerateChaptersJob_Directive(
    public val id: String,
    @SerialName("run_id") public val runId: String,
)
