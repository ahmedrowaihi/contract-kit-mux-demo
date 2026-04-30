package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class TranslateCaptionsJob_Workflow(
    public val raw: String,
) {
    @SerialName("translate-captions") TRANSLATE_CAPTIONS("translate-captions"),
}
