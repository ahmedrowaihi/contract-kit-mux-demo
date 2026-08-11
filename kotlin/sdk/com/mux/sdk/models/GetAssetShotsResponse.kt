package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class GetAssetShotsResponse(
    public val data: AssetShots,
)
