package com.mux.sdk.models

import kotlinx.datetime.Instant
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class Asset_RecordingTimes(
    @SerialName("started_at") public val startedAt: Instant? = null,
    public val duration: Double? = null,
    public val type: Asset_RecordingTimes_Type? = null,
)
