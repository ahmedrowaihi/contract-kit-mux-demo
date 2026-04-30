package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class WebhookAsset_NonStandardInputReasons_UnexpectedMediaFileParameters(
    public val raw: String,
) {
    @SerialName("non-standard") NON_STANDARD("non-standard"),
}
