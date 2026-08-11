package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class AssetShots(
    public val status: AssetShots_Status,
    @SerialName("shots_manifest_url") public val shotsManifestUrl: String? = null,
    public val errors: AssetShots_Errors? = null,
)
