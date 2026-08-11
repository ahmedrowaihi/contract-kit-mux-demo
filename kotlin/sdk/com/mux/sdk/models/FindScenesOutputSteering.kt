package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class FindScenesOutputSteering(
    public val scope: OutputSteeringScope? = null,
    @SerialName("segmentation_strategy") public val segmentationStrategy: FindScenesSegmentationStrategy? = null,
    @SerialName("title_style") public val titleStyle: FindScenesTitleStyle? = null,
    @SerialName("narration_detail") public val narrationDetail: FindScenesNarrationDetail? = null,
    public val audience: String? = null,
    @SerialName("brand_terms") public val brandTerms: Any? = null,
    @SerialName("topic_taxonomy") public val topicTaxonomy: OutputSteeringTaxonomy? = null,
)
