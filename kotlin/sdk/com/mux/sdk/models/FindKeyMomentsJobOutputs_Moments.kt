package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class FindKeyMomentsJobOutputs_Moments(
    @SerialName("start_ms") public val startMs: Double,
    @SerialName("end_ms") public val endMs: Double,
    public val cues: List<FindKeyMomentsJobOutputs_Moments_Cues>,
    @SerialName("overall_score") public val overallScore: Double,
    public val title: String,
    @SerialName("quotable_segment") public val quotableSegment: KeyMomentQuotableSegment? = null,
    @SerialName("audible_narrative") public val audibleNarrative: String,
    @SerialName("notable_audible_concepts") public val notableAudibleConcepts: List<String>,
    @SerialName("visual_narrative") public val visualNarrative: String? = null,
    @SerialName("notable_visual_concepts") public val notableVisualConcepts: List<FindKeyMomentsJobOutputs_Moments_NotableVisualConcepts>? = null,
)
