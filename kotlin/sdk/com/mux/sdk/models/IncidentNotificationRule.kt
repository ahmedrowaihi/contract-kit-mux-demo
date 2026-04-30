package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class IncidentNotificationRule(
    public val status: String,
    public val rules: List<NotificationRule>,
    @SerialName("property_id") public val propertyId: String,
    public val id: String,
    public val action: String,
)
