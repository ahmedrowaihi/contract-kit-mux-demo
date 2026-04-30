package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class PlaybackID(
    public val id: String,
    public val policy: PlaybackPolicy,
    @SerialName("drm_configuration_id") public val drmConfigurationId: String? = null,
)
