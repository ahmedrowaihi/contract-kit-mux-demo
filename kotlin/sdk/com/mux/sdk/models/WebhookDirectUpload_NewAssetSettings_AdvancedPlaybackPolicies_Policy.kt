package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class WebhookDirectUpload_NewAssetSettings_AdvancedPlaybackPolicies_Policy(
    public val raw: String,
) {
    @SerialName("public") PUBLIC("public"),
    @SerialName("signed") SIGNED("signed"),
    @SerialName("drm") DRM("drm"),
}
