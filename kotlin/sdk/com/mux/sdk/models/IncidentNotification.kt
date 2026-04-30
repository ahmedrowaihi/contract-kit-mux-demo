package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class IncidentNotification(
    @SerialName("queued_at") public val queuedAt: String,
    public val id: Long,
    @SerialName("attempted_at") public val attemptedAt: String,
)
