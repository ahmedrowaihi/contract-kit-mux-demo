package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class ListMonitoringDimensionsResponse_Data(
    public val name: String,
    @SerialName("display_name") public val displayName: String,
)
