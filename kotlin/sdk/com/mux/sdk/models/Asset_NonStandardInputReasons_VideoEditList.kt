package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class Asset_NonStandardInputReasons_VideoEditList(
    public val raw: String,
) {
    @SerialName("non-standard") NON_STANDARD("non-standard"),
}
