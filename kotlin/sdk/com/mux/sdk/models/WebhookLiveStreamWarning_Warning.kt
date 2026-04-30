package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class WebhookLiveStreamWarning_Warning(
    public val type: String? = null,
    public val message: String? = null,
)
