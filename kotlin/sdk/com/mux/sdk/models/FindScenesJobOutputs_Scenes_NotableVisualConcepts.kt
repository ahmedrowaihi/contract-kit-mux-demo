package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class FindScenesJobOutputs_Scenes_NotableVisualConcepts(
    public val concept: String,
    public val score: Double,
    public val rationale: String,
)
