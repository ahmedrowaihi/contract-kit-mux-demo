package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class Asset_StaticRenditions(
    public val status: Asset_StaticRenditions_Status? = null,
    public val files: List<StaticRendition>? = null,
)
