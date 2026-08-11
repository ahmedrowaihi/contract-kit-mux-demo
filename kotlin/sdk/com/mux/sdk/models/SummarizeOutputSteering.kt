package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class SummarizeOutputSteering(
    @SerialName("tag_taxonomy") public val tagTaxonomy: SummaryTagTaxonomy? = null,
    @SerialName("summary_style") public val summaryStyle: SummaryStyle? = null,
    public val audience: String? = null,
    @SerialName("brand_terms") public val brandTerms: OutputSteeringBrandTerms? = null,
)
