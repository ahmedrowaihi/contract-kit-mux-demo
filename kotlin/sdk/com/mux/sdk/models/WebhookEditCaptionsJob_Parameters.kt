package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookEditCaptionsJob_Parameters(
    @SerialName("asset_id") public val assetId: String,
    @SerialName("track_id") public val trackId: String,
    @SerialName("auto_censor_profanity") public val autoCensorProfanity: WebhookEditCaptionsJob_Parameters_AutoCensorProfanity? = null,
    public val replacements: List<WebhookEditCaptionsJob_Parameters_Replacements>? = null,
    @SerialName("upload_to_mux") public val uploadToMux: Boolean? = null,
    @SerialName("delete_original_track") public val deleteOriginalTrack: Boolean? = null,
    @SerialName("track_name_suffix") public val trackNameSuffix: String? = null,
)
