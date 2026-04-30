package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class WebhookAskQuestionsJob_Outputs_Answers(
    public val question: String,
    public val answer: String?,
    public val confidence: Double,
    public val reasoning: String,
    public val skipped: Boolean,
)
