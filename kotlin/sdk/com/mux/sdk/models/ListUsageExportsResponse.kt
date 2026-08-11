package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class ListUsageExportsResponse(
    public val data: List<UsageExport>,
    public val meta: UsageExportsMeta,
)
