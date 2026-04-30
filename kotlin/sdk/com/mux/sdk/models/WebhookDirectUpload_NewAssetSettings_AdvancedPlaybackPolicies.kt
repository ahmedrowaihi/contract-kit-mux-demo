package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookDirectUpload_NewAssetSettings_AdvancedPlaybackPolicies(
    public val policy: WebhookDirectUpload_NewAssetSettings_AdvancedPlaybackPolicies_Policy? = null,
    @SerialName("drm_configuration_id") public val drmConfigurationId: String? = null,
)
