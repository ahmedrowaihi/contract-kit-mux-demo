package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class NodeStateDispatched(
    @SerialName("reference_id") public val referenceId: String,
    public val status: NodeStateDispatched_Status,
    @SerialName("workflow_name") public val workflowName: NodeStateDispatched_WorkflowName,
    @SerialName("job_id") public val jobId: String,
)
