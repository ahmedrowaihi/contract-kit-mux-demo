package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class ModerateJobOutputs(
    @SerialName("thumbnail_scores") public val thumbnailScores: List<ModerateJobOutputs_ThumbnailScores>,
    @SerialName("max_scores") public val maxScores: ModerateJobOutputs_MaxScores,
    @SerialName("exceeds_threshold") public val exceedsThreshold: Boolean,
    @SerialName("flagged_action") public val flaggedAction: ModerateJobOutputs_FlaggedAction? = null,
)
