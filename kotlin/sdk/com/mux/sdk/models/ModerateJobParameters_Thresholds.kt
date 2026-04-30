package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class ModerateJobParameters_Thresholds(
    public val sexual: Double? = null,
    public val violence: Double? = null,
)
