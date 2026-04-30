package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class ListAssetsResponse(
    @SerialName("next_cursor") public val nextCursor: String,
    public val data: List<Asset>,
)
