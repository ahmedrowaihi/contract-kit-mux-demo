package com.mux.sdk.models

import kotlinx.datetime.Instant
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class BaseWebhookEvent(
    public val type: String,
    public val id: String,
    @SerialName("created_at") public val createdAt: Instant,
    public val `object`: BaseWebhookEvent_Object,
    public val environment: BaseWebhookEvent_Environment,
    public val attempts: List<BaseWebhookEvent_Attempts>,
    @SerialName("request_id") public val requestId: String? = null,
    public val accessor: String? = null,
    @SerialName("accessor_source") public val accessorSource: String? = null,
)
