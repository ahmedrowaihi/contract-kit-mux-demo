package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class UpdateLiveStreamNewAssetSettingsStaticRenditionsRequest(
    @SerialName("static_renditions") public val staticRenditions: List<CreateStaticRenditionRequest>,
)
