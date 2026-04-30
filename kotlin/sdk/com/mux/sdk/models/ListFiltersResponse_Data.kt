package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class ListFiltersResponse_Data(
    public val basic: List<String>,
    public val advanced: List<String>,
)
