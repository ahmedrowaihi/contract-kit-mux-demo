package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class UpdateReferrerDomainRestrictionRequest(
    @SerialName("allowed_domains") public val allowedDomains: List<String>,
    @SerialName("allow_no_referrer") public val allowNoReferrer: Boolean? = null,
)
