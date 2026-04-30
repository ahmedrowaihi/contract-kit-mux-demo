package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookAsset_NonStandardInputReasons(
    @SerialName("video_codec") public val videoCodec: String? = null,
    @SerialName("audio_codec") public val audioCodec: String? = null,
    @SerialName("video_gop_size") public val videoGopSize: WebhookAsset_NonStandardInputReasons_VideoGopSize? = null,
    @SerialName("video_frame_rate") public val videoFrameRate: String? = null,
    @SerialName("video_resolution") public val videoResolution: String? = null,
    @SerialName("video_bitrate") public val videoBitrate: WebhookAsset_NonStandardInputReasons_VideoBitrate? = null,
    @SerialName("pixel_aspect_ratio") public val pixelAspectRatio: String? = null,
    @SerialName("video_edit_list") public val videoEditList: WebhookAsset_NonStandardInputReasons_VideoEditList? = null,
    @SerialName("audio_edit_list") public val audioEditList: WebhookAsset_NonStandardInputReasons_AudioEditList? = null,
    @SerialName("unexpected_media_file_parameters") public val unexpectedMediaFileParameters: WebhookAsset_NonStandardInputReasons_UnexpectedMediaFileParameters? = null,
    @SerialName("unsupported_pixel_format") public val unsupportedPixelFormat: String? = null,
    @SerialName("unexpected_video_parameters") public val unexpectedVideoParameters: String? = null,
)
