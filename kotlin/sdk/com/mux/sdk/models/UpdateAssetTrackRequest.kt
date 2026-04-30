package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class UpdateAssetTrackRequest(
    @SerialName("language_code") public val languageCode: String? = null,
    public val name: String? = null,
    @SerialName("closed_captions") public val closedCaptions: Boolean? = null,
    public val passthrough: String? = null,
)
