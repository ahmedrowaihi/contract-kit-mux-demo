package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookSummarizeJob_Parameters_PromptOverrides(
    public val task: String? = null,
    public val title: String? = null,
    public val description: String? = null,
    public val keywords: String? = null,
    @SerialName("quality_guidelines") public val qualityGuidelines: String? = null,
)
