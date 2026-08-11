package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookModerateJob_Parameters(
    @SerialName("asset_id") public val assetId: String,
    @SerialName("language_code") public val languageCode: String? = null,
    public val thresholds: WebhookModerateJob_Parameters_Thresholds? = null,
    @SerialName("sampling_interval") public val samplingInterval: Int? = null,
    @SerialName("max_samples") public val maxSamples: Int? = null,
    @SerialName("on_flagged") public val onFlagged: WebhookModerateJob_Parameters_OnFlagged? = null,
)
