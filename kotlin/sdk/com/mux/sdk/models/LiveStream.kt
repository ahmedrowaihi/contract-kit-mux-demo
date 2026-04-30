package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class LiveStream(
    public val id: String,
    @SerialName("created_at") public val createdAt: String,
    @SerialName("stream_key") public val streamKey: String,
    @SerialName("active_asset_id") public val activeAssetId: String? = null,
    @SerialName("recent_asset_ids") public val recentAssetIds: List<String>? = null,
    public val status: LiveStreamStatus,
    @SerialName("playback_ids") public val playbackIds: List<PlaybackID>? = null,
    @SerialName("new_asset_settings") public val newAssetSettings: AssetOptions? = null,
    public val passthrough: String? = null,
    @SerialName("audio_only") public val audioOnly: Boolean? = null,
    @SerialName("embedded_subtitles") public val embeddedSubtitles: List<LiveStreamEmbeddedSubtitleSettings>? = null,
    @SerialName("generated_subtitles") public val generatedSubtitles: List<LiveStreamGeneratedSubtitleSettings>? = null,
    @SerialName("reconnect_window") public val reconnectWindow: Float? = null,
    @SerialName("use_slate_for_standard_latency") public val useSlateForStandardLatency: Boolean? = null,
    @SerialName("reconnect_slate_url") public val reconnectSlateUrl: String? = null,
    @SerialName("reduced_latency") public val reducedLatency: Boolean? = null,
    @SerialName("low_latency") public val lowLatency: Boolean? = null,
    @SerialName("simulcast_targets") public val simulcastTargets: List<SimulcastTarget>? = null,
    @SerialName("latency_mode") public val latencyMode: LiveStream_LatencyMode,
    public val test: Boolean? = null,
    @SerialName("max_continuous_duration") public val maxContinuousDuration: MaxContinuousDuration,
    @SerialName("srt_passphrase") public val srtPassphrase: String? = null,
    @SerialName("active_ingest_protocol") public val activeIngestProtocol: LiveStream_ActiveIngestProtocol? = null,
    public val meta: LiveStreamMetadata? = null,
)
