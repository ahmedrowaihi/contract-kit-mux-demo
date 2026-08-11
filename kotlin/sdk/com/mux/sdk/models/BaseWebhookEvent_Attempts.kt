package com.mux.sdk.models

import kotlinx.datetime.Instant
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class BaseWebhookEvent_Attempts(
    @SerialName("webhook_id") public val webhookId: Int? = null,
    @SerialName("response_status_code") public val responseStatusCode: Int? = null,
    @SerialName("response_headers") public val responseHeaders: Map<String, String>? = null,
    @SerialName("response_body") public val responseBody: String? = null,
    @SerialName("max_attempts") public val maxAttempts: Int? = null,
    public val id: String? = null,
    @SerialName("created_at") public val createdAt: Instant? = null,
    public val address: String? = null,
)
