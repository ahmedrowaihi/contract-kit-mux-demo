package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class AssetProgress(
    public val state: AssetProgress_State,
    public val progress: Double,
)
