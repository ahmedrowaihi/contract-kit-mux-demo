package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class GenerateEngagementInsightsJob(
    public val id: String,
    public val passthrough: String? = null,
    @SerialName("units_consumed") public val unitsConsumed: Int,
    public val directive: JobDirectiveContext? = null,
    @SerialName("created_at") public val createdAt: Int,
    @SerialName("updated_at") public val updatedAt: Int,
    public val workflow: GenerateEngagementInsightsJob_Workflow,
    public val parameters: GenerateEngagementInsightsJobParameters,
    public val status: JobStatus,
    public val outputs: GenerateEngagementInsightsJobOutputs? = null,
    public val errors: List<JobError>? = null,
    public val resources: Resources? = null,
)
