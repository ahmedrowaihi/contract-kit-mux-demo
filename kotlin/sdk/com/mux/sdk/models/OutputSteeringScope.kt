package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class OutputSteeringScope(
    @SerialName("start_time") public val startTime: Double? = null,
    @SerialName("end_time") public val endTime: Double? = null,
)
