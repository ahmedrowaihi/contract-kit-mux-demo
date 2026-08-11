package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookGenerateChaptersJob_Parameters(
    @SerialName("asset_id") public val assetId: String,
    @SerialName("language_code") public val languageCode: String? = null,
    @SerialName("output_language_code") public val outputLanguageCode: String? = null,
    @SerialName("output_steering") public val outputSteering: WebhookGenerateChaptersJob_Parameters_OutputSteering? = null,
    @SerialName("prompt_overrides") public val promptOverrides: WebhookGenerateChaptersJob_Parameters_PromptOverrides? = null,
)
