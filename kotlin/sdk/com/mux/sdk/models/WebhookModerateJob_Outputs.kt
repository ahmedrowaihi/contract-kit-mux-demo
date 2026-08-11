package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookModerateJob_Outputs(
    @SerialName("thumbnail_scores") public val thumbnailScores: List<WebhookModerateJob_Outputs_ThumbnailScores>,
    @SerialName("max_scores") public val maxScores: WebhookModerateJob_Outputs_MaxScores,
    @SerialName("exceeds_threshold") public val exceedsThreshold: Boolean,
    @SerialName("flagged_action") public val flaggedAction: WebhookModerateJob_Outputs_FlaggedAction? = null,
)
