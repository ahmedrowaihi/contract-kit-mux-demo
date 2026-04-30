package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class InputTrack(
    public val type: String,
    public val duration: Double? = null,
    public val encoding: String? = null,
    public val width: Long? = null,
    public val height: Long? = null,
    @SerialName("frame_rate") public val frameRate: Double? = null,
    @SerialName("sample_rate") public val sampleRate: Long? = null,
    @SerialName("sample_size") public val sampleSize: Long? = null,
    public val channels: Long? = null,
)
