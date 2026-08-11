package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class GenerateEngagementInsightsJob_Workflow(
    public val raw: String,
) {
    @SerialName("generate-engagement-insights") GENERATE_ENGAGEMENT_INSIGHTS("generate-engagement-insights"),
}
