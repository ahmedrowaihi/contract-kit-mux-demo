package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class UpdateUserAgentRestrictionRequest(
    @SerialName("allow_no_user_agent") public val allowNoUserAgent: Boolean,
    @SerialName("allow_high_risk_user_agent") public val allowHighRiskUserAgent: Boolean,
)
