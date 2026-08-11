package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookLiveStream_NewAssetSettings(
    public val inputs: List<WebhookLiveStream_NewAssetSettings_Inputs>? = null,
    @SerialName("playback_policies") public val playbackPolicies: List<WebhookLiveStream_NewAssetSettings_PlaybackPolicies>? = null,
    @SerialName("advanced_playback_policies") public val advancedPlaybackPolicies: List<WebhookLiveStream_NewAssetSettings_AdvancedPlaybackPolicies>? = null,
    public val passthrough: String? = null,
    @SerialName("mp4_support") public val mp4Support: WebhookLiveStream_NewAssetSettings_Mp4Support? = null,
    @SerialName("normalize_audio") public val normalizeAudio: Boolean? = null,
    @SerialName("master_access") public val masterAccess: WebhookLiveStream_NewAssetSettings_MasterAccess? = null,
    public val test: Boolean? = null,
    @SerialName("max_resolution_tier") public val maxResolutionTier: WebhookLiveStream_NewAssetSettings_MaxResolutionTier? = null,
    @SerialName("encoding_tier") public val encodingTier: WebhookLiveStream_NewAssetSettings_EncodingTier? = null,
    @SerialName("video_quality") public val videoQuality: WebhookLiveStream_NewAssetSettings_VideoQuality? = null,
    @SerialName("static_renditions") public val staticRenditions: List<WebhookLiveStream_NewAssetSettings_StaticRenditions>? = null,
    public val meta: WebhookLiveStream_NewAssetSettings_Meta? = null,
    @SerialName("copy_overlays") public val copyOverlays: Boolean? = null,
    public val directives: List<WebhookLiveStream_NewAssetSettings_Directives>? = null,
    @SerialName("generate_shots") public val generateShots: Boolean? = null,
)
