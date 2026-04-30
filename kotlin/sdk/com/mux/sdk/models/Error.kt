package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class Error(
    public val id: Long,
    public val percentage: Double,
    public val notes: String,
    public val message: String,
    @SerialName("last_seen") public val lastSeen: String,
    public val description: String,
    public val count: Long,
    public val code: Long,
    @SerialName("player_error_code") public val playerErrorCode: String,
)
