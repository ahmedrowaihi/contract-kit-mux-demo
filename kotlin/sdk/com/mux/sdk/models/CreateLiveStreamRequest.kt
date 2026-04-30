package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class CreateLiveStreamRequest(
    @SerialName("playback_policy") public val playbackPolicy: List<PlaybackPolicy>? = null,
    @SerialName("playback_policies") public val playbackPolicies: List<PlaybackPolicy>? = null,
    @SerialName("advanced_playback_policies") public val advancedPlaybackPolicies: List<CreatePlaybackIDRequest>? = null,
    @SerialName("new_asset_settings") public val newAssetSettings: AssetOptions? = null,
    @SerialName("reconnect_window") public val reconnectWindow: Float? = null,
    @SerialName("use_slate_for_standard_latency") public val useSlateForStandardLatency: Boolean? = null,
    @SerialName("reconnect_slate_url") public val reconnectSlateUrl: String? = null,
    public val passthrough: String? = null,
    @SerialName("audio_only") public val audioOnly: Boolean? = null,
    @SerialName("embedded_subtitles") public val embeddedSubtitles: List<LiveStreamEmbeddedSubtitleRequest>? = null,
    @SerialName("generated_subtitles") public val generatedSubtitles: List<LiveStreamGeneratedSubtitleRequest>? = null,
    @SerialName("reduced_latency") public val reducedLatency: Boolean? = null,
    @SerialName("low_latency") public val lowLatency: Boolean? = null,
    @SerialName("latency_mode") public val latencyMode: CreateLiveStreamRequest_LatencyMode? = null,
    public val test: Boolean? = null,
    @SerialName("simulcast_targets") public val simulcastTargets: List<CreateSimulcastTargetRequest>? = null,
    @SerialName("max_continuous_duration") public val maxContinuousDuration: MaxContinuousDuration? = null,
    public val meta: LiveStreamMetadata? = null,
)
