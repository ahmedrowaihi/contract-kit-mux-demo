package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class CreateStaticRenditionResponse(
    public val data: StaticRendition,
)
