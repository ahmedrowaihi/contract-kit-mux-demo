package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class NodeStateWaitingForResources(
    @SerialName("reference_id") public val referenceId: String,
    public val status: NodeStateWaitingForResources_Status,
    @SerialName("workflow_name") public val workflowName: NodeStateWaitingForResources_WorkflowName,
)
