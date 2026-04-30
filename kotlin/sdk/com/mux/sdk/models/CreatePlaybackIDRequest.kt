package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class CreatePlaybackIDRequest(
    public val policy: PlaybackPolicy? = null,
    @SerialName("drm_configuration_id") public val drmConfigurationId: String? = null,
)
