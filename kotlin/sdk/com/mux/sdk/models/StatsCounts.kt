package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class StatsCounts(
    public val views: Any? = null,
    public val viewers: Any? = null,
    @SerialName("updated_at") public val updatedAt: Any? = null,
)
