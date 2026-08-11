package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookEditCaptionsJob_Parameters_Replacements(
    public val find: String,
    public val replace: String,
    @SerialName("case_sensitive") public val caseSensitive: Boolean? = null,
)
