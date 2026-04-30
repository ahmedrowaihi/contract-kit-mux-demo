package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class BaseWebhookEvent_Environment(
    public val name: String,
    public val id: String,
)
