package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookDirectUpload_NewAssetSettings(
    public val inputs: List<WebhookDirectUpload_NewAssetSettings_Inputs>? = null,
    @SerialName("playback_policies") public val playbackPolicies: List<WebhookDirectUpload_NewAssetSettings_PlaybackPolicies>? = null,
    @SerialName("advanced_playback_policies") public val advancedPlaybackPolicies: List<WebhookDirectUpload_NewAssetSettings_AdvancedPlaybackPolicies>? = null,
    public val passthrough: String? = null,
    @SerialName("mp4_support") public val mp4Support: WebhookDirectUpload_NewAssetSettings_Mp4Support? = null,
    @SerialName("normalize_audio") public val normalizeAudio: Boolean? = null,
    @SerialName("master_access") public val masterAccess: WebhookDirectUpload_NewAssetSettings_MasterAccess? = null,
    public val test: Boolean? = null,
    @SerialName("max_resolution_tier") public val maxResolutionTier: WebhookDirectUpload_NewAssetSettings_MaxResolutionTier? = null,
    @SerialName("encoding_tier") public val encodingTier: WebhookDirectUpload_NewAssetSettings_EncodingTier? = null,
    @SerialName("video_quality") public val videoQuality: WebhookDirectUpload_NewAssetSettings_VideoQuality? = null,
    @SerialName("static_renditions") public val staticRenditions: List<WebhookDirectUpload_NewAssetSettings_StaticRenditions>? = null,
    public val meta: WebhookDirectUpload_NewAssetSettings_Meta? = null,
    @SerialName("copy_overlays") public val copyOverlays: Boolean? = null,
    public val directives: List<WebhookDirectUpload_NewAssetSettings_Directives>? = null,
    @SerialName("generate_shots") public val generateShots: Boolean? = null,
)
