package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class FindKeyMomentsJobParameters_TargetDurationMs(
    public val min: Int,
    public val max: Int,
)
