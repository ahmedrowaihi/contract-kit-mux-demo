package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class TrackResourceDeclaration(
    @SerialName("reference_id") public val referenceId: String,
    public val type: TrackResourceDeclaration_Type,
    public val kind: TrackResourceDeclaration_Kind,
    public val language: String? = null,
    public val source: Source? = null,
)
