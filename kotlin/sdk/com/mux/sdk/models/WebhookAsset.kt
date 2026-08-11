package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookAsset(
    public val id: String,
    @SerialName("created_at") public val createdAt: Int,
    public val status: WebhookAsset_Status,
    public val duration: Double? = null,
    @SerialName("max_stored_resolution") public val maxStoredResolution: WebhookAsset_MaxStoredResolution? = null,
    @SerialName("resolution_tier") public val resolutionTier: WebhookAsset_ResolutionTier? = null,
    @SerialName("max_resolution_tier") public val maxResolutionTier: WebhookAsset_MaxResolutionTier,
    @SerialName("encoding_tier") public val encodingTier: WebhookAsset_EncodingTier,
    @SerialName("video_quality") public val videoQuality: WebhookAsset_VideoQuality? = null,
    @SerialName("max_stored_frame_rate") public val maxStoredFrameRate: Double? = null,
    @SerialName("aspect_ratio") public val aspectRatio: String? = null,
    @SerialName("playback_ids") public val playbackIds: List<WebhookAsset_PlaybackIds>? = null,
    public val tracks: List<WebhookAsset_Tracks>? = null,
    public val errors: WebhookAsset_Errors? = null,
    @SerialName("upload_id") public val uploadId: String? = null,
    @SerialName("is_live") public val isLive: Boolean? = null,
    public val passthrough: String? = null,
    @SerialName("live_stream_id") public val liveStreamId: String? = null,
    public val master: WebhookAsset_Master? = null,
    @SerialName("master_access") public val masterAccess: WebhookAsset_MasterAccess,
    @SerialName("mp4_support") public val mp4Support: WebhookAsset_Mp4Support? = null,
    @SerialName("source_asset_id") public val sourceAssetId: String? = null,
    @SerialName("normalize_audio") public val normalizeAudio: Boolean? = null,
    @SerialName("static_renditions") public val staticRenditions: WebhookAsset_StaticRenditions? = null,
    @SerialName("recording_times") public val recordingTimes: List<WebhookAsset_RecordingTimes>? = null,
    @SerialName("non_standard_input_reasons") public val nonStandardInputReasons: WebhookAsset_NonStandardInputReasons? = null,
    public val test: Boolean? = null,
    @SerialName("ingest_type") public val ingestType: WebhookAsset_IngestType? = null,
    public val meta: WebhookAsset_Meta? = null,
    public val progress: WebhookAsset_Progress,
    public val directives: List<WebhookAsset_Directives>? = null,
    @SerialName("generate_shots") public val generateShots: Boolean? = null,
    public val shots: WebhookAsset_Shots? = null,
)
