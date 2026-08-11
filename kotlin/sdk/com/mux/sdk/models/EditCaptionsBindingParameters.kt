package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class EditCaptionsBindingParameters(
    @SerialName("auto_censor_profanity") public val autoCensorProfanity: EditCaptionsBindingParameters_AutoCensorProfanity? = null,
    public val replacements: List<EditCaptionsBindingParameters_Replacements>? = null,
    @SerialName("upload_to_mux") public val uploadToMux: Boolean? = null,
    @SerialName("delete_original_track") public val deleteOriginalTrack: Boolean? = null,
    @SerialName("track_name_suffix") public val trackNameSuffix: String? = null,
)
