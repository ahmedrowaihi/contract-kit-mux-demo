package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class IncidentBreakdown(
    public val value: String,
    public val name: String,
    public val id: String,
)
