package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookTranslateCaptionsJob_Parameters(
    @SerialName("asset_id") public val assetId: String,
    @SerialName("track_id") public val trackId: String,
    @SerialName("to_language_code") public val toLanguageCode: String,
    @SerialName("upload_to_mux") public val uploadToMux: Boolean? = null,
)
