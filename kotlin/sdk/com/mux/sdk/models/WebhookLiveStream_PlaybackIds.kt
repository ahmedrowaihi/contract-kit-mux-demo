package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookLiveStream_PlaybackIds(
    public val id: String,
    public val policy: WebhookLiveStream_PlaybackIds_Policy,
    @SerialName("drm_configuration_id") public val drmConfigurationId: String? = null,
)
