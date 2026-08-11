package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class NodeStateWaitingForSourceWorkflow_Status(
    public val raw: String,
) {
    @SerialName("waiting_for_source_workflow") WAITING_FOR_SOURCE_WORKFLOW("waiting_for_source_workflow"),
}
