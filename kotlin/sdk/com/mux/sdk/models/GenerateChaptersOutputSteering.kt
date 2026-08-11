package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class GenerateChaptersOutputSteering(
    @SerialName("chapter_style") public val chapterStyle: ChapterStyle? = null,
    @SerialName("chapter_granularity") public val chapterGranularity: ChapterGranularity? = null,
    public val audience: String? = null,
    @SerialName("brand_terms") public val brandTerms: OutputSteeringBrandTerms? = null,
)
