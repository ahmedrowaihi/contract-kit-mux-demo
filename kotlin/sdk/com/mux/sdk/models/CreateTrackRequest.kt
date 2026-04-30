package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class CreateTrackRequest(
    public val url: String,
    public val type: CreateTrackRequest_Type,
    @SerialName("text_type") public val textType: CreateTrackRequest_TextType? = null,
    @SerialName("language_code") public val languageCode: String,
    public val name: String? = null,
    @SerialName("closed_captions") public val closedCaptions: Boolean? = null,
    public val passthrough: String? = null,
)
