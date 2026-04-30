package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookTranslateCaptionsJob_Outputs(
    @SerialName("track_id") public val trackId: String? = null,
    @SerialName("uploaded_track_id") public val uploadedTrackId: String? = null,
    @SerialName("temporary_vtt_url") public val temporaryVttUrl: String? = null,
)
