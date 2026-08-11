package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookSummarizeJob(
    public val id: String,
    public val passthrough: String? = null,
    @SerialName("units_consumed") public val unitsConsumed: Int,
    public val directive: WebhookSummarizeJob_Directive? = null,
    @SerialName("created_at") public val createdAt: Int,
    @SerialName("updated_at") public val updatedAt: Int,
    public val workflow: WebhookSummarizeJob_Workflow,
    public val parameters: WebhookSummarizeJob_Parameters,
    public val status: WebhookSummarizeJob_Status,
    public val outputs: WebhookSummarizeJob_Outputs? = null,
    public val errors: List<WebhookSummarizeJob_Errors>? = null,
    public val resources: WebhookSummarizeJob_Resources? = null,
)
