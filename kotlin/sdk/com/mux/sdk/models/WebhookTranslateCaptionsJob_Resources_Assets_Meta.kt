package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookTranslateCaptionsJob_Resources_Assets_Meta(
    public val title: String? = null,
    @SerialName("creator_id") public val creatorId: String? = null,
    @SerialName("external_id") public val externalId: String? = null,
)
