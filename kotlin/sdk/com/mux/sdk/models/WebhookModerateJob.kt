package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookModerateJob(
    public val id: String,
    public val passthrough: String? = null,
    @SerialName("units_consumed") public val unitsConsumed: Int,
    public val directive: WebhookModerateJob_Directive? = null,
    @SerialName("created_at") public val createdAt: Int,
    @SerialName("updated_at") public val updatedAt: Int,
    public val workflow: WebhookModerateJob_Workflow,
    public val parameters: WebhookModerateJob_Parameters,
    public val status: WebhookModerateJob_Status,
    public val outputs: WebhookModerateJob_Outputs? = null,
    public val errors: List<WebhookModerateJob_Errors>? = null,
    public val resources: WebhookModerateJob_Resources? = null,
)
