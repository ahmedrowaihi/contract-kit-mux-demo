package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookModerateJob_Resources_Assets(
    public val id: String,
    public val meta: WebhookModerateJob_Resources_Assets_Meta? = null,
    public val passthrough: String? = null,
    @SerialName("_links") public val Links: WebhookModerateJob_Resources_Assets_Links,
)
