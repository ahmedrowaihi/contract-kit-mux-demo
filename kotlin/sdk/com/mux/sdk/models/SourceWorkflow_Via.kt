package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class SourceWorkflow_Via(
    public val raw: String,
) {
    @SerialName("workflow") WORKFLOW("workflow"),
}
