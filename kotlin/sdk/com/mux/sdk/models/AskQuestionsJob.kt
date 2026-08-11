package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class AskQuestionsJob(
    public val id: String,
    public val passthrough: String? = null,
    @SerialName("units_consumed") public val unitsConsumed: Int,
    public val directive: JobDirectiveContext? = null,
    @SerialName("created_at") public val createdAt: Int,
    @SerialName("updated_at") public val updatedAt: Int,
    public val workflow: AskQuestionsJob_Workflow,
    public val parameters: AskQuestionsJobParameters,
    public val status: JobStatus,
    public val outputs: AskQuestionsJobOutputs? = null,
    public val errors: List<JobError>? = null,
    public val resources: Resources? = null,
)
