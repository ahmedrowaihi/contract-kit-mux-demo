package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class UsageExportsMeta(
    public val page: Int,
    public val pages: Int,
    public val limit: Int,
    public val total: Int,
)
