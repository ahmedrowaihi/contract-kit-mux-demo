package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class GenerateEngagementInsightsBinding(
    @SerialName("reference_id") public val referenceId: String,
    public val workflow: GenerateEngagementInsightsBinding_Workflow,
    public val inputs: List<String>? = null,
    public val params: GenerateEngagementInsightsBindingParameters? = null,
)
