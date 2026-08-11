package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class DirectiveRun(
    @SerialName("run_id") public val runId: String,
    @SerialName("subject_id") public val subjectId: String,
    public val status: DirectiveRun_Status,
)
