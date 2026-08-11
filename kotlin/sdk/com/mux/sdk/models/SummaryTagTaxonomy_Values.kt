package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class SummaryTagTaxonomy_Values(
    public val label: String,
    public val description: String? = null,
    public val aliases: List<String>? = null,
)
