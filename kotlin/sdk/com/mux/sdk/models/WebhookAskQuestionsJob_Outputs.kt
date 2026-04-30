package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class WebhookAskQuestionsJob_Outputs(
    public val answers: List<WebhookAskQuestionsJob_Outputs_Answers>,
)
