package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class NotificationRule(
    public val value: String,
    public val name: String,
    public val id: String,
)
