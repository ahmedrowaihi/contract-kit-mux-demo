package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookGenerateChaptersJob(
    public val id: String,
    public val passthrough: String? = null,
    @SerialName("units_consumed") public val unitsConsumed: Int,
    public val directive: WebhookGenerateChaptersJob_Directive? = null,
    @SerialName("created_at") public val createdAt: Int,
    @SerialName("updated_at") public val updatedAt: Int,
    public val workflow: WebhookGenerateChaptersJob_Workflow,
    public val parameters: WebhookGenerateChaptersJob_Parameters,
    public val status: WebhookGenerateChaptersJob_Status,
    public val outputs: WebhookGenerateChaptersJob_Outputs? = null,
    public val errors: List<WebhookGenerateChaptersJob_Errors>? = null,
    public val resources: WebhookGenerateChaptersJob_Resources? = null,
)
