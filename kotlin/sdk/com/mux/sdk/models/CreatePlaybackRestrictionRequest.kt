package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class CreatePlaybackRestrictionRequest(
    public val referrer: ReferrerDomainRestrictionRequest,
    @SerialName("user_agent") public val userAgent: UserAgentRestrictionRequest,
)
