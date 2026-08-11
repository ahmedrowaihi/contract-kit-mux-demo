package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookEditCaptionsJob_Resources_Assets(
    public val id: String,
    public val meta: WebhookEditCaptionsJob_Resources_Assets_Meta? = null,
    public val passthrough: String? = null,
    @SerialName("_links") public val Links: WebhookEditCaptionsJob_Resources_Assets_Links,
)
