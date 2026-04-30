package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class Metric(
    public val value: Double,
    public val type: String,
    public val name: String,
    public val metric: String,
    public val measurement: String? = null,
)
