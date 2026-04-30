package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class GetHlsManifest_Param_RenditionOrder(
    public val raw: String,
) {
    @SerialName("desc") DESC("desc"),
}
