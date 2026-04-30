package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class DRMConfigurationResponse(
    public val data: DRMConfiguration,
)
