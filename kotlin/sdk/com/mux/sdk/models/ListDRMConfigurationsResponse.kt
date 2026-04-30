package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class ListDRMConfigurationsResponse(
    public val data: List<DRMConfiguration>,
)
