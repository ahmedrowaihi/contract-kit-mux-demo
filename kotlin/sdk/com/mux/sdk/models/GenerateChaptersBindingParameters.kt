package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class GenerateChaptersBindingParameters(
    @SerialName("language_code") public val languageCode: String? = null,
    @SerialName("output_language_code") public val outputLanguageCode: String? = null,
    @SerialName("output_steering") public val outputSteering: GenerateChaptersOutputSteering? = null,
    @SerialName("prompt_overrides") public val promptOverrides: GenerateChaptersBindingParameters_PromptOverrides? = null,
)
