package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookSummarizeJob_Parameters_OutputSteering_TagTaxonomy(
    public val name: String? = null,
    public val values: List<WebhookSummarizeJob_Parameters_OutputSteering_TagTaxonomy_Values>,
    @SerialName("allow_other") public val allowOther: Boolean,
)
