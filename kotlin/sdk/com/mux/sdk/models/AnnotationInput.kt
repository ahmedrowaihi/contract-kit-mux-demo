package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class AnnotationInput(
    public val note: String,
    public val date: Long,
    @SerialName("sub_property_id") public val subPropertyId: String? = null,
)
