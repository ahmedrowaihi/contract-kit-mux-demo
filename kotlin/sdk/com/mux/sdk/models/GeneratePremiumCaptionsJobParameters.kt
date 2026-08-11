package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class GeneratePremiumCaptionsJobParameters(
    @SerialName("asset_id") public val assetId: String,
    @SerialName("language_code") public val languageCode: String? = null,
    @SerialName("replace_existing") public val replaceExisting: Boolean? = null,
    @SerialName("track_name") public val trackName: String? = null,
    @SerialName("include_speakers") public val includeSpeakers: Boolean? = null,
    @SerialName("include_words") public val includeWords: Boolean? = null,
    @SerialName("upload_to_mux") public val uploadToMux: Boolean? = null,
    public val phrases: GeneratePremiumCaptionsPhrases? = null,
)
