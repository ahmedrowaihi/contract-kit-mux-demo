package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookGenerateChaptersJob_Parameters_PromptOverrides(
    public val task: String? = null,
    @SerialName("output_format") public val outputFormat: String? = null,
    @SerialName("chapter_guidelines") public val chapterGuidelines: String? = null,
    @SerialName("title_guidelines") public val titleGuidelines: String? = null,
)
