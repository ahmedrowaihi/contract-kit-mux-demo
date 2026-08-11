package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class RunDirectiveRequest(
    @SerialName("asset_id") public val assetId: String,
)
