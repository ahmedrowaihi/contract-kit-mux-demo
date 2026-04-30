package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class Asset_NonStandardInputReasons(
    @SerialName("video_codec") public val videoCodec: String? = null,
    @SerialName("audio_codec") public val audioCodec: String? = null,
    @SerialName("video_gop_size") public val videoGopSize: Asset_NonStandardInputReasons_VideoGopSize? = null,
    @SerialName("video_frame_rate") public val videoFrameRate: String? = null,
    @SerialName("video_resolution") public val videoResolution: String? = null,
    @SerialName("video_bitrate") public val videoBitrate: Asset_NonStandardInputReasons_VideoBitrate? = null,
    @SerialName("pixel_aspect_ratio") public val pixelAspectRatio: String? = null,
    @SerialName("video_edit_list") public val videoEditList: Asset_NonStandardInputReasons_VideoEditList? = null,
    @SerialName("audio_edit_list") public val audioEditList: Asset_NonStandardInputReasons_AudioEditList? = null,
    @SerialName("unexpected_media_file_parameters") public val unexpectedMediaFileParameters: Asset_NonStandardInputReasons_UnexpectedMediaFileParameters? = null,
    @SerialName("unsupported_pixel_format") public val unsupportedPixelFormat: String? = null,
)
