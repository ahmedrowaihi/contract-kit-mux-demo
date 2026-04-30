package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class SimulcastTarget(
    public val id: String,
    public val passthrough: String? = null,
    public val status: SimulcastTarget_Status,
    @SerialName("stream_key") public val streamKey: String? = null,
    public val url: String,
    @SerialName("error_severity") public val errorSeverity: SimulcastTarget_ErrorSeverity? = null,
)
