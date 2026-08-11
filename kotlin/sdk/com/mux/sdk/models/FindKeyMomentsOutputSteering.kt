package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class FindKeyMomentsOutputSteering(
    public val scope: Any? = null,
    @SerialName("selection_strategy") public val selectionStrategy: KeyMomentsSelectionStrategy? = null,
    @SerialName("title_style") public val titleStyle: KeyMomentsTitleStyle? = null,
    public val audience: String? = null,
    @SerialName("brand_terms") public val brandTerms: OutputSteeringBrandTerms? = null,
    @SerialName("topic_taxonomy") public val topicTaxonomy: Any? = null,
    @SerialName("rubric_priorities") public val rubricPriorities: List<KeyMomentsRubricPriority>? = null,
)
