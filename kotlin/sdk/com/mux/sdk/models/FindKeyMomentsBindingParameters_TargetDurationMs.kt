package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class FindKeyMomentsBindingParameters_TargetDurationMs(
    public val min: Int,
    public val max: Int,
)
