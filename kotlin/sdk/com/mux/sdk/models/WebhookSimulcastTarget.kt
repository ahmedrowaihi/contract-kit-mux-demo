package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookSimulcastTarget(
    public val id: String,
    public val passthrough: String? = null,
    public val status: WebhookSimulcastTarget_Status,
    @SerialName("stream_key") public val streamKey: String? = null,
    public val url: String,
    @SerialName("error_severity") public val errorSeverity: WebhookSimulcastTarget_ErrorSeverity? = null,
    @SerialName("live_stream_id") public val liveStreamId: String? = null,
)
