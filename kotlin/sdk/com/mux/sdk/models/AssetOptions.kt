package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class AssetOptions(
    public val input: List<InputSettings>? = null,
    public val inputs: List<InputSettings>? = null,
    @SerialName("playback_policy") public val playbackPolicy: List<PlaybackPolicy>? = null,
    @SerialName("playback_policies") public val playbackPolicies: List<PlaybackPolicy>? = null,
    @SerialName("advanced_playback_policies") public val advancedPlaybackPolicies: List<CreatePlaybackIDRequest>? = null,
    public val passthrough: String? = null,
    @SerialName("mp4_support") public val mp4Support: AssetOptions_Mp4Support? = null,
    @SerialName("normalize_audio") public val normalizeAudio: Boolean? = null,
    @SerialName("master_access") public val masterAccess: AssetOptions_MasterAccess? = null,
    public val test: Boolean? = null,
    @SerialName("max_resolution_tier") public val maxResolutionTier: AssetOptions_MaxResolutionTier? = null,
    @SerialName("encoding_tier") public val encodingTier: AssetOptions_EncodingTier? = null,
    @SerialName("video_quality") public val videoQuality: AssetOptions_VideoQuality? = null,
    @SerialName("static_renditions") public val staticRenditions: List<CreateStaticRenditionRequest>? = null,
    public val meta: AssetMetadata? = null,
    @SerialName("copy_overlays") public val copyOverlays: Boolean? = null,
    public val directives: List<AssetDirective>? = null,
    @SerialName("generate_shots") public val generateShots: Boolean? = null,
)
