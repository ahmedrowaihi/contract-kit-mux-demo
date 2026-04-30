package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class StatsCountsResponse(
    public val data: StatsCounts,
)
