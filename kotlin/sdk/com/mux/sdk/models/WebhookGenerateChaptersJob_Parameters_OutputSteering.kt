package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookGenerateChaptersJob_Parameters_OutputSteering(
    @SerialName("chapter_style") public val chapterStyle: WebhookGenerateChaptersJob_Parameters_OutputSteering_ChapterStyle? = null,
    @SerialName("chapter_granularity") public val chapterGranularity: WebhookGenerateChaptersJob_Parameters_OutputSteering_ChapterGranularity? = null,
    public val audience: String? = null,
    @SerialName("brand_terms") public val brandTerms: List<String>? = null,
)
