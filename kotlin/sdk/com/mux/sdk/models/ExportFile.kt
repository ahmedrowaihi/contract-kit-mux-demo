package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class ExportFile(
    public val version: Int,
    public val type: String,
    public val path: String,
)
