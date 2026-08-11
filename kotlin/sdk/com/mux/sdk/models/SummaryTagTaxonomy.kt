package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class SummaryTagTaxonomy(
    public val name: String? = null,
    public val values: List<SummaryTagTaxonomy_Values>,
    @SerialName("allow_other") public val allowOther: Boolean,
)
