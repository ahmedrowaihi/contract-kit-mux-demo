package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class GenerateEngagementInsightsJobOutputs_MomentInsights(
    @SerialName("start_ms") public val startMs: Double,
    @SerialName("end_ms") public val endMs: Double,
    @SerialName("engagement_score") public val engagementScore: Double,
    public val insight: String,
)
