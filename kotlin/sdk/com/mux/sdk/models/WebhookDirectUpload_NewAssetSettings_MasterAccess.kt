package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class WebhookDirectUpload_NewAssetSettings_MasterAccess(
    public val raw: String,
) {
    @SerialName("none") NONE("none"),
    @SerialName("temporary") TEMPORARY("temporary"),
}
