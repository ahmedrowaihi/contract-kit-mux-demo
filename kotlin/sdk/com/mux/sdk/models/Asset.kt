package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class Asset(
    public val id: String,
    @SerialName("created_at") public val createdAt: String,
    public val status: Asset_Status,
    public val duration: Double? = null,
    @SerialName("max_stored_resolution") public val maxStoredResolution: Asset_MaxStoredResolution? = null,
    @SerialName("resolution_tier") public val resolutionTier: Asset_ResolutionTier? = null,
    @SerialName("max_resolution_tier") public val maxResolutionTier: Asset_MaxResolutionTier,
    @SerialName("encoding_tier") public val encodingTier: Asset_EncodingTier,
    @SerialName("video_quality") public val videoQuality: Asset_VideoQuality? = null,
    @SerialName("max_stored_frame_rate") public val maxStoredFrameRate: Double? = null,
    @SerialName("aspect_ratio") public val aspectRatio: String? = null,
    @SerialName("playback_ids") public val playbackIds: List<PlaybackID>? = null,
    public val tracks: List<Track>? = null,
    public val errors: Asset_Errors? = null,
    @SerialName("upload_id") public val uploadId: String? = null,
    @SerialName("is_live") public val isLive: Boolean? = null,
    public val passthrough: String? = null,
    @SerialName("live_stream_id") public val liveStreamId: String? = null,
    public val master: Asset_Master? = null,
    @SerialName("master_access") public val masterAccess: Asset_MasterAccess,
    @SerialName("mp4_support") public val mp4Support: Asset_Mp4Support? = null,
    @SerialName("source_asset_id") public val sourceAssetId: String? = null,
    @SerialName("normalize_audio") public val normalizeAudio: Boolean? = null,
    @SerialName("static_renditions") public val staticRenditions: Asset_StaticRenditions? = null,
    @SerialName("recording_times") public val recordingTimes: List<Asset_RecordingTimes>? = null,
    @SerialName("non_standard_input_reasons") public val nonStandardInputReasons: Asset_NonStandardInputReasons? = null,
    public val test: Boolean? = null,
    @SerialName("ingest_type") public val ingestType: Asset_IngestType? = null,
    public val meta: AssetMetadata? = null,
    public val progress: AssetProgress,
    public val directives: List<AssetDirective>? = null,
    @SerialName("generate_shots") public val generateShots: Boolean? = null,
    public val shots: AssetShots? = null,
)
