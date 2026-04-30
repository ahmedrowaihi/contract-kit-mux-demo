package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class PlaybackRestriction(
    public val id: String,
    @SerialName("created_at") public val createdAt: String,
    @SerialName("updated_at") public val updatedAt: String,
    public val referrer: ReferrerDomainRestrictionSettings,
    @SerialName("user_agent") public val userAgent: UserAgentRestrictionSettings,
)
