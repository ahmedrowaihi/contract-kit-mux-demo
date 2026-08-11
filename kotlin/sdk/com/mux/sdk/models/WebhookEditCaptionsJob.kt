package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookEditCaptionsJob(
    public val id: String,
    public val passthrough: String? = null,
    @SerialName("units_consumed") public val unitsConsumed: Int,
    public val directive: WebhookEditCaptionsJob_Directive? = null,
    @SerialName("created_at") public val createdAt: Int,
    @SerialName("updated_at") public val updatedAt: Int,
    public val workflow: WebhookEditCaptionsJob_Workflow,
    public val parameters: WebhookEditCaptionsJob_Parameters,
    public val status: WebhookEditCaptionsJob_Status,
    public val outputs: WebhookEditCaptionsJob_Outputs? = null,
    public val errors: List<WebhookEditCaptionsJob_Errors>? = null,
    public val resources: WebhookEditCaptionsJob_Resources? = null,
)
