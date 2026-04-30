package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class Upload_Error(
    public val type: String? = null,
    public val message: String? = null,
)
