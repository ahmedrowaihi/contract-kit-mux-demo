package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class Asset_Master(
    public val status: Asset_Master_Status? = null,
    public val url: String? = null,
)
