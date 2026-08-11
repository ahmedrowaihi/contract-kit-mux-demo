package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class NodeStateWaitingForSourceWorkflow(
    @SerialName("reference_id") public val referenceId: String,
    public val status: NodeStateWaitingForSourceWorkflow_Status,
    @SerialName("workflow_name") public val workflowName: NodeStateWaitingForSourceWorkflow_WorkflowName,
    @SerialName("source_workflows") public val sourceWorkflows: List<String>,
)
