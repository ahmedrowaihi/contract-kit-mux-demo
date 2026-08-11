package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookFindKeyMomentsJob(
    public val id: String,
    public val passthrough: String? = null,
    @SerialName("units_consumed") public val unitsConsumed: Int,
    public val directive: WebhookFindKeyMomentsJob_Directive? = null,
    @SerialName("created_at") public val createdAt: Int,
    @SerialName("updated_at") public val updatedAt: Int,
    public val workflow: WebhookFindKeyMomentsJob_Workflow,
    public val parameters: WebhookFindKeyMomentsJob_Parameters,
    public val status: WebhookFindKeyMomentsJob_Status,
    public val outputs: WebhookFindKeyMomentsJob_Outputs? = null,
    public val errors: List<WebhookFindKeyMomentsJob_Errors>? = null,
    public val resources: WebhookFindKeyMomentsJob_Resources? = null,
)
