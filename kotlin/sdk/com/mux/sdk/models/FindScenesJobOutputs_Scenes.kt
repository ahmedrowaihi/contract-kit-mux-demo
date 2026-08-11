package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class FindScenesJobOutputs_Scenes(
    @SerialName("start_ms") public val startMs: Double,
    @SerialName("end_ms") public val endMs: Double,
    public val title: String,
    public val cues: List<FindScenesJobOutputs_Scenes_Cues>,
    @SerialName("audible_narrative") public val audibleNarrative: String? = null,
    @SerialName("blended_narrative") public val blendedNarrative: String? = null,
    @SerialName("notable_audible_concepts") public val notableAudibleConcepts: List<String>? = null,
    @SerialName("visual_narrative") public val visualNarrative: String? = null,
    @SerialName("notable_visual_concepts") public val notableVisualConcepts: List<FindScenesJobOutputs_Scenes_NotableVisualConcepts>? = null,
    public val shots: List<FindScenesJobOutputs_Scenes_Shots>? = null,
    @SerialName("shot_count") public val shotCount: Int,
)
