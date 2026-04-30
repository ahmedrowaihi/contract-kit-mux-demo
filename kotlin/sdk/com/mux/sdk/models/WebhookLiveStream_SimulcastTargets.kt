package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookLiveStream_SimulcastTargets(
    public val id: String,
    public val passthrough: String? = null,
    public val status: WebhookLiveStream_SimulcastTargets_Status,
    @SerialName("stream_key") public val streamKey: String? = null,
    public val url: String,
    @SerialName("error_severity") public val errorSeverity: WebhookLiveStream_SimulcastTargets_ErrorSeverity? = null,
)
