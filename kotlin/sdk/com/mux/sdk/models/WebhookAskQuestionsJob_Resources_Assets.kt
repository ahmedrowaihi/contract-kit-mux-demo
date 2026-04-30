package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookAskQuestionsJob_Resources_Assets(
    public val id: String,
    public val meta: WebhookAskQuestionsJob_Resources_Assets_Meta? = null,
    public val passthrough: String? = null,
    @SerialName("_links") public val Links: WebhookAskQuestionsJob_Resources_Assets_Links,
)
