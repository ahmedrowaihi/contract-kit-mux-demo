package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class GenerateEngagementInsightsJobOutputs(
    @SerialName("moment_insights") public val momentInsights: List<GenerateEngagementInsightsJobOutputs_MomentInsights>,
    @SerialName("overall_insight") public val overallInsight: GenerateEngagementInsightsJobOutputs_OverallInsight,
)
