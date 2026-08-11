package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class TranslateAudioJobOutputs(
    @SerialName("uploaded_track_id") public val uploadedTrackId: String? = null,
    @SerialName("temporary_audio_url") public val temporaryAudioUrl: String? = null,
)
