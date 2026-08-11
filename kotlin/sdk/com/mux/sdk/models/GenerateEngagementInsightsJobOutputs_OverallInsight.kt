package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class GenerateEngagementInsightsJobOutputs_OverallInsight(
    public val summary: String,
    public val trends: List<String>,
)
