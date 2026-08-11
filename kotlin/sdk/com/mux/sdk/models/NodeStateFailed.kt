package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class NodeStateFailed(
    @SerialName("reference_id") public val referenceId: String,
    public val status: NodeStateFailed_Status,
    public val reason: String,
)
