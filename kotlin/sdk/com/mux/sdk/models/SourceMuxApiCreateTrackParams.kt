package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class SourceMuxApiCreateTrackParams(
    public val url: String,
    @SerialName("language_code") public val languageCode: String,
    public val type: SourceMuxApiCreateTrackParams_Type,
)
