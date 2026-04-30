package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class InputFile(
    @SerialName("container_format") public val containerFormat: String? = null,
    public val tracks: List<InputTrack>? = null,
)
