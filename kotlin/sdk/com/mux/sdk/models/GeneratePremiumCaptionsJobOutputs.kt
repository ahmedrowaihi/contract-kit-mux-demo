package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class GeneratePremiumCaptionsJobOutputs(
    @SerialName("track_id") public val trackId: String? = null,
    @SerialName("language_code") public val languageCode: String,
    @SerialName("temporary_srt_url") public val temporarySrtUrl: String? = null,
    @SerialName("temporary_words_url") public val temporaryWordsUrl: String? = null,
    @SerialName("replaced_track_id") public val replacedTrackId: String? = null,
)
