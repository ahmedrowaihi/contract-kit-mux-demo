package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class ShotsResourceDeclaration(
    @SerialName("reference_id") public val referenceId: String,
    public val type: ShotsResourceDeclaration_Type,
    public val source: Source? = null,
)
