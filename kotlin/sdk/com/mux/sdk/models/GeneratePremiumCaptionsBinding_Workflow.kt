package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class GeneratePremiumCaptionsBinding_Workflow(
    public val raw: String,
) {
    @SerialName("generate-premium-captions") GENERATE_PREMIUM_CAPTIONS("generate-premium-captions"),
}
