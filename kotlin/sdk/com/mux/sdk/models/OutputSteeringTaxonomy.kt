package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class OutputSteeringTaxonomy(
    public val name: String? = null,
    public val values: List<OutputSteeringTaxonomyValue>,
    @SerialName("allow_other") public val allowOther: Boolean,
)
