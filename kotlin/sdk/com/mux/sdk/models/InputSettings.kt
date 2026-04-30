package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class InputSettings(
    public val url: String? = null,
    @SerialName("overlay_settings") public val overlaySettings: InputSettings_OverlaySettings? = null,
    @SerialName("generated_subtitles") public val generatedSubtitles: List<AssetGeneratedSubtitleSettings>? = null,
    @SerialName("start_time") public val startTime: Double? = null,
    @SerialName("end_time") public val endTime: Double? = null,
    public val type: InputSettings_Type? = null,
    @SerialName("text_type") public val textType: InputSettings_TextType? = null,
    @SerialName("language_code") public val languageCode: String? = null,
    public val name: String? = null,
    @SerialName("closed_captions") public val closedCaptions: Boolean? = null,
    public val passthrough: String? = null,
)
