package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class UpdateAssetRequest(
    public val passthrough: String? = null,
    public val meta: AssetMetadata? = null,
)
