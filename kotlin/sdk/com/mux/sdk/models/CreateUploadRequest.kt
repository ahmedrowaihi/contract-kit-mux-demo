package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class CreateUploadRequest(
    public val timeout: Int? = null,
    @SerialName("cors_origin") public val corsOrigin: String,
    @SerialName("new_asset_settings") public val newAssetSettings: AssetOptions? = null,
    public val test: Boolean? = null,
)
