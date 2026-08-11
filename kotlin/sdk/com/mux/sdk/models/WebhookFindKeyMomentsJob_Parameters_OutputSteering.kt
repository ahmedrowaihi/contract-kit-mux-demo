package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookFindKeyMomentsJob_Parameters_OutputSteering(
    public val scope: Any? = null,
    @SerialName("selection_strategy") public val selectionStrategy: WebhookFindKeyMomentsJob_Parameters_OutputSteering_SelectionStrategy? = null,
    @SerialName("title_style") public val titleStyle: WebhookFindKeyMomentsJob_Parameters_OutputSteering_TitleStyle? = null,
    public val audience: String? = null,
    @SerialName("brand_terms") public val brandTerms: List<String>? = null,
    @SerialName("topic_taxonomy") public val topicTaxonomy: Any? = null,
    @SerialName("rubric_priorities") public val rubricPriorities: List<WebhookFindKeyMomentsJob_Parameters_OutputSteering_RubricPriorities>? = null,
)
