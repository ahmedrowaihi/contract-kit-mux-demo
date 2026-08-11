package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class EditCaptionsBinding(
    @SerialName("reference_id") public val referenceId: String,
    public val workflow: EditCaptionsBinding_Workflow,
    public val inputs: List<String>? = null,
    public val params: EditCaptionsBindingParameters? = null,
)
