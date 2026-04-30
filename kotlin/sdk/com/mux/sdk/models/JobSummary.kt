package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class JobSummary(
    public val id: String,
    public val workflow: JobSummary_Workflow,
    public val status: JobStatus,
    @SerialName("created_at") public val createdAt: Int,
    @SerialName("updated_at") public val updatedAt: Int,
    @SerialName("_links") public val Links: JobSummary_Links,
)
