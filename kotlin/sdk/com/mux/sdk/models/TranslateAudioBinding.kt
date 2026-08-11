package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class TranslateAudioBinding(
    @SerialName("reference_id") public val referenceId: String,
    public val workflow: TranslateAudioBinding_Workflow,
    public val inputs: List<String>? = null,
    public val params: TranslateAudioBindingParameters,
)
