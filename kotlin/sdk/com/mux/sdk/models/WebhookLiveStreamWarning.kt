package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookLiveStreamWarning(
    public val id: String? = null,
    @SerialName("stream_key") public val streamKey: String? = null,
    @SerialName("active_asset_id") public val activeAssetId: String? = null,
    public val status: WebhookLiveStreamWarning_Status? = null,
    public val passthrough: String? = null,
    public val warning: WebhookLiveStreamWarning_Warning? = null,
)
