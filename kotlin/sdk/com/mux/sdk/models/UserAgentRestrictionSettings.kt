package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class UserAgentRestrictionSettings(
    @SerialName("allow_no_user_agent") public val allowNoUserAgent: Boolean? = null,
    @SerialName("allow_high_risk_user_agent") public val allowHighRiskUserAgent: Boolean? = null,
)
