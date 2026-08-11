package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class TranslateAudioJobParameters(
    @SerialName("asset_id") public val assetId: String,
    @SerialName("to_language_code") public val toLanguageCode: String,
    @SerialName("upload_to_mux") public val uploadToMux: Boolean? = null,
)
