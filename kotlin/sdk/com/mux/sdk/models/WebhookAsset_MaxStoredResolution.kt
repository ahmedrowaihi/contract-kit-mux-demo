package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class WebhookAsset_MaxStoredResolution(
    public val raw: String,
) {
    @SerialName("Audio only") AUDIO_ONLY("Audio only"),
    @SerialName("SD") SD("SD"),
    @SerialName("HD") HD("HD"),
    @SerialName("FHD") FHD("FHD"),
    @SerialName("UHD") UHD("UHD"),
}
