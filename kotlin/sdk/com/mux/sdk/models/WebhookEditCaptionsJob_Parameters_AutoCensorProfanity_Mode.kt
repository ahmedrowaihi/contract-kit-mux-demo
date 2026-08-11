package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class WebhookEditCaptionsJob_Parameters_AutoCensorProfanity_Mode(
    public val raw: String,
) {
    @SerialName("blank") BLANK("blank"),
    @SerialName("remove") REMOVE("remove"),
    @SerialName("mask") MASK("mask"),
}
