package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class UpdateLiveStreamNewAssetSettings_MasterAccess(
    public val raw: String,
) {
    @SerialName("temporary") TEMPORARY("temporary"),
    @SerialName("none") NONE("none"),
}
