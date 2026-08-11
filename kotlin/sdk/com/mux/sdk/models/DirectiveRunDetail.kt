package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class DirectiveRunDetail(
    @SerialName("run_id") public val runId: String,
    @SerialName("subject_id") public val subjectId: String,
    public val status: DirectiveRunDetail_Status,
    @SerialName("node_states") public val nodeStates: List<NodeState>,
    @SerialName("started_at") public val startedAt: Int,
    @SerialName("completed_at") public val completedAt: Int?,
)
