package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookEditCaptionsJob_Outputs(
    @SerialName("total_replacement_count") public val totalReplacementCount: Int,
    @SerialName("uploaded_track_id") public val uploadedTrackId: String? = null,
    @SerialName("temporary_vtt_url") public val temporaryVttUrl: String? = null,
)
