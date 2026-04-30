package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookAssetWarning(
    public val id: String? = null,
    @SerialName("live_stream_id") public val liveStreamId: String? = null,
    @SerialName("source_asset_id") public val sourceAssetId: String? = null,
    @SerialName("upload_id") public val uploadId: String? = null,
    public val status: WebhookAssetWarning_Status? = null,
    public val passthrough: String? = null,
    public val warning: WebhookAssetWarning_Warning? = null,
)
