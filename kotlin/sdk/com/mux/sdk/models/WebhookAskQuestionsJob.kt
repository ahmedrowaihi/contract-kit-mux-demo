package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookAskQuestionsJob(
    public val id: String,
    public val passthrough: String? = null,
    @SerialName("units_consumed") public val unitsConsumed: Int,
    public val directive: WebhookAskQuestionsJob_Directive? = null,
    @SerialName("created_at") public val createdAt: Int,
    @SerialName("updated_at") public val updatedAt: Int,
    public val workflow: WebhookAskQuestionsJob_Workflow,
    public val parameters: WebhookAskQuestionsJob_Parameters,
    public val status: WebhookAskQuestionsJob_Status,
    public val outputs: WebhookAskQuestionsJob_Outputs? = null,
    public val errors: List<WebhookAskQuestionsJob_Errors>? = null,
    public val resources: WebhookAskQuestionsJob_Resources? = null,
)
