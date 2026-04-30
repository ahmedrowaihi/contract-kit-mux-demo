package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class Resources(
    public val assets: List<SlimlineAsset>,
)
