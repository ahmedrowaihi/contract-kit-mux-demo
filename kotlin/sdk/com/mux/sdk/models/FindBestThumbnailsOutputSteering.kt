package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class FindBestThumbnailsOutputSteering(
    public val scope: Any? = null,
    @SerialName("selection_strategy") public val selectionStrategy: FindBestThumbnailsSelectionStrategy? = null,
    @SerialName("looking_for") public val lookingFor: String? = null,
    public val audience: String? = null,
    @SerialName("campaign_style") public val campaignStyle: String? = null,
    @SerialName("scoring_priorities") public val scoringPriorities: List<FindBestThumbnailsScoringPriority>? = null,
)
