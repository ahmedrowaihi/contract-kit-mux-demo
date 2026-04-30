package com.mux.sdk.models

import kotlinx.datetime.Instant
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class Annotation(
    public val id: String,
    public val note: String,
    public val date: Instant,
    @SerialName("sub_property_id") public val subPropertyId: String? = null,
)
