package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookSummarizeJob_Parameters_OutputSteering(
    @SerialName("tag_taxonomy") public val tagTaxonomy: WebhookSummarizeJob_Parameters_OutputSteering_TagTaxonomy? = null,
    @SerialName("summary_style") public val summaryStyle: WebhookSummarizeJob_Parameters_OutputSteering_SummaryStyle? = null,
    public val audience: String? = null,
    @SerialName("brand_terms") public val brandTerms: List<String>? = null,
)
