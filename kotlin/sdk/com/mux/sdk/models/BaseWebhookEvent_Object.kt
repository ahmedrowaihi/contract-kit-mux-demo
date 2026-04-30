package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class BaseWebhookEvent_Object(
    public val type: String,
    public val id: String,
)
