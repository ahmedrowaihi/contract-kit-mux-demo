package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class UploadResponse(
    public val data: Upload,
)
