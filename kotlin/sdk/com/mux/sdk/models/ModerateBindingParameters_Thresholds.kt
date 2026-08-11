package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class ModerateBindingParameters_Thresholds(
    public val sexual: Double? = null,
    public val violence: Double? = null,
)
