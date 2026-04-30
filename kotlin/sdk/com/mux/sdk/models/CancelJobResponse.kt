package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class CancelJobResponse(
    public val data: JobSummary,
)
