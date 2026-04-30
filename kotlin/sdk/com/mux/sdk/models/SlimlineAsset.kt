package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class SlimlineAsset(
    public val id: String,
    public val meta: SlimlineAsset_Meta? = null,
    public val passthrough: String? = null,
    @SerialName("_links") public val Links: SlimlineAsset_Links,
)
