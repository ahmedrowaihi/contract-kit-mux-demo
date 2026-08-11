package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookTranslateCaptionsJob(
    public val id: String,
    public val passthrough: String? = null,
    @SerialName("units_consumed") public val unitsConsumed: Int,
    public val directive: WebhookTranslateCaptionsJob_Directive? = null,
    @SerialName("created_at") public val createdAt: Int,
    @SerialName("updated_at") public val updatedAt: Int,
    public val workflow: WebhookTranslateCaptionsJob_Workflow,
    public val parameters: WebhookTranslateCaptionsJob_Parameters,
    public val status: WebhookTranslateCaptionsJob_Status,
    public val outputs: WebhookTranslateCaptionsJob_Outputs? = null,
    public val errors: List<WebhookTranslateCaptionsJob_Errors>? = null,
    public val resources: WebhookTranslateCaptionsJob_Resources? = null,
)
