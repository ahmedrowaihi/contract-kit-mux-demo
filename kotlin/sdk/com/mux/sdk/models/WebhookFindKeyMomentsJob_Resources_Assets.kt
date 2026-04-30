package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookFindKeyMomentsJob_Resources_Assets(
    public val id: String,
    public val meta: WebhookFindKeyMomentsJob_Resources_Assets_Meta? = null,
    public val passthrough: String? = null,
    @SerialName("_links") public val Links: WebhookFindKeyMomentsJob_Resources_Assets_Links,
)
