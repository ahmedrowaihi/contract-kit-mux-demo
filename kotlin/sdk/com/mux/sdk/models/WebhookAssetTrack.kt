package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookAssetTrack(
    public val id: String? = null,
    public val type: WebhookAssetTrack_Type? = null,
    public val duration: Double? = null,
    @SerialName("max_width") public val maxWidth: Long? = null,
    @SerialName("max_height") public val maxHeight: Long? = null,
    @SerialName("max_frame_rate") public val maxFrameRate: Double? = null,
    @SerialName("max_channels") public val maxChannels: Long? = null,
    @SerialName("max_channel_layout") public val maxChannelLayout: String? = null,
    @SerialName("text_type") public val textType: WebhookAssetTrack_TextType? = null,
    @SerialName("text_source") public val textSource: WebhookAssetTrack_TextSource? = null,
    @SerialName("language_code") public val languageCode: String? = null,
    public val name: String? = null,
    @SerialName("closed_captions") public val closedCaptions: Boolean? = null,
    public val passthrough: String? = null,
    public val status: WebhookAssetTrack_Status? = null,
    public val primary: Boolean? = null,
    @SerialName("auto_language_confidence") public val autoLanguageConfidence: Double? = null,
    @SerialName("asset_id") public val assetId: String? = null,
    public val error: WebhookAssetTrack_Error? = null,
)
