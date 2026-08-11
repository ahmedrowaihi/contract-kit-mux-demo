package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class WebhookEditCaptionsJob_Workflow(
    public val raw: String,
) {
    @SerialName("edit-captions") EDIT_CAPTIONS("edit-captions"),
}
