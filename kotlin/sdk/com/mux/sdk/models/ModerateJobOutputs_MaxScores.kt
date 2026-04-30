package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class ModerateJobOutputs_MaxScores(
    public val sexual: Double,
    public val violence: Double,
)
