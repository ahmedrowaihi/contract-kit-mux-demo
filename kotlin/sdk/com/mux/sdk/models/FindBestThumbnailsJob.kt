package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class FindBestThumbnailsJob(
    public val id: String,
    public val passthrough: String? = null,
    @SerialName("units_consumed") public val unitsConsumed: Int,
    public val directive: JobDirectiveContext? = null,
    @SerialName("created_at") public val createdAt: Int,
    @SerialName("updated_at") public val updatedAt: Int,
    public val workflow: FindBestThumbnailsJob_Workflow,
    public val parameters: FindBestThumbnailsJobParameters,
    public val status: JobStatus,
    public val outputs: FindBestThumbnailsJobOutputs? = null,
    public val errors: List<JobError>? = null,
    public val resources: Resources? = null,
)
